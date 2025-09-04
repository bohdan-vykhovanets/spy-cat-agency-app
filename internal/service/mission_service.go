package service

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/models"
	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/repository"
)

var (
	ErrMissionNotFound  = errors.New("mission not found")
	ErrTargetNotFound   = errors.New("target not found")
	ErrMissionCompleted = errors.New("operation not allowed on completed mission")
	ErrTargetCompleted  = errors.New("operation not allowed on completed target")
	ErrCatNotAvailable  = errors.New("cat is already on another active mission")
	ErrMissionAssigned  = errors.New("mission cannot be deleted, a cat is assigned")
	ErrTooManyTargets   = errors.New("a mission cannot have more than 3 targets")
)

type MissionService interface {
	CreateMission(targets []models.Target) (*models.Mission, error)
	GetMission(id string) (*models.Mission, error)
	ListMissions() ([]models.Mission, error)
	DeleteMission(id string) error
	AssignCatToMission(missionID, catID string) error
	AddTargetToMission(missionID string, target models.Target) (*models.Target, error)
	DeleteTargetFromMission(targetID string) error
	UpdateTargetNotes(targetID, notes string) error
	CompleteTarget(targetID string) error
}

type missionService struct {
	db   *sql.DB
	repo repository.MissionRepository
}

func NewMissionService(db *sql.DB, repo repository.MissionRepository) MissionService {
	return &missionService{db: db, repo: repo}
}

func (s *missionService) CreateMission(targets []models.Target) (*models.Mission, error) {
	if len(targets) < 1 || len(targets) > 3 {
		return nil, errors.New("mission must have between 1 and 3 targets")
	}

	tx, err := s.repo.BeginTx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	mission := &models.Mission{}
	if err := s.repo.CreateMission(tx, mission); err != nil {
		return nil, err
	}

	for i := range targets {
		targets[i].MissionID = mission.ID
		if err := s.repo.CreateTarget(tx, &targets[i]); err != nil {
			return nil, err
		}
	}
	mission.Targets = targets
	return mission, tx.Commit()
}

func (s *missionService) GetMission(id string) (*models.Mission, error) {
	mission, err := s.repo.GetMissionByID(s.db, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMissionNotFound
		}
		return nil, err
	}

	targets, err := s.repo.GetTargetsByMissionID(s.db, id)
	if err != nil {
		return nil, err
	}
	mission.Targets = targets

	return mission, nil
}

func (s *missionService) ListMissions() ([]models.Mission, error) {
	missions, err := s.repo.GetAllMissions(s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to get all missions: %w", err)
	}

	if len(missions) == 0 {
		return missions, nil
	}

	missionIDs := make([]string, len(missions))
	for i, m := range missions {
		missionIDs[i] = m.ID
	}

	targets, err := s.repo.GetTargetsForMissions(s.db, missionIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get targets for missions: %w", err)
	}

	targetsByMissionID := make(map[string][]models.Target)
	for _, t := range targets {
		targetsByMissionID[t.MissionID] = append(targetsByMissionID[t.MissionID], t)
	}

	for i := range missions {
		if targets, ok := targetsByMissionID[missions[i].ID]; ok {
			missions[i].Targets = targets
		} else {
			missions[i].Targets = []models.Target{}
		}
	}

	return missions, nil
}

func (s *missionService) DeleteMission(id string) error {
	tx, err := s.repo.BeginTx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	mission, err := s.repo.GetMissionByID(tx, id)
	if err != nil {
		return ErrMissionNotFound
	}
	if mission.CatID != nil {
		return ErrMissionAssigned
	}
	if err := s.repo.DeleteMission(tx, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *missionService) AssignCatToMission(missionID, catID string) error {
	tx, err := s.repo.BeginTx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	mission, err := s.repo.GetMissionByID(tx, missionID)
	if err != nil {
		return ErrMissionNotFound
	}
	if mission.Completed {
		return ErrMissionCompleted
	}

	isUnavailable, err := s.repo.IsCatOnActiveMission(tx, catID, missionID)
	if err != nil {
		return err
	}
	if isUnavailable {
		return ErrCatNotAvailable
	}

	if err := s.repo.AssignCatToMission(tx, missionID, catID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *missionService) AddTargetToMission(missionID string, target models.Target) (*models.Target, error) {
	tx, err := s.repo.BeginTx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	mission, err := s.repo.GetMissionByID(tx, missionID)
	if err != nil {
		return nil, ErrMissionNotFound
	}
	if mission.Completed {
		return nil, ErrMissionCompleted
	}
	targets, err := s.repo.GetTargetsByMissionID(tx, missionID)
	if err != nil {
		return nil, err
	}
	if len(targets) >= 3 {
		return nil, ErrTooManyTargets
	}

	target.MissionID = missionID
	if err := s.repo.CreateTarget(tx, &target); err != nil {
		return nil, err
	}
	return &target, tx.Commit()
}

func (s *missionService) DeleteTargetFromMission(targetID string) error {
	tx, err := s.repo.BeginTx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	target, err := s.repo.GetTargetByID(tx, targetID)
	if err != nil {
		return ErrTargetNotFound
	}
	if target.Completed {
		return ErrTargetCompleted
	}
	if err := s.repo.DeleteTarget(tx, targetID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *missionService) UpdateTargetNotes(targetID, notes string) error {
	tx, err := s.repo.BeginTx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	target, err := s.repo.GetTargetByID(tx, targetID)
	if err != nil {
		return ErrTargetNotFound
	}
	if target.Completed {
		return ErrTargetCompleted
	}

	mission, err := s.repo.GetMissionByID(tx, target.MissionID)
	if err != nil {
		return ErrMissionNotFound
	}
	if mission.Completed {
		return ErrMissionCompleted
	}

	if err := s.repo.UpdateTargetNotes(tx, targetID, notes); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *missionService) CompleteTarget(targetID string) error {
	tx, err := s.repo.BeginTx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	target, err := s.repo.GetTargetByID(tx, targetID)
	if err != nil {
		return ErrTargetNotFound
	}
	if err := s.repo.UpdateTargetStatus(tx, targetID, true); err != nil {
		return err
	}

	targets, err := s.repo.GetTargetsByMissionID(tx, target.MissionID)
	if err != nil {
		return err
	}

	allComplete := true
	for _, t := range targets {
		if !t.Completed {
			allComplete = false
			break
		}
	}

	if allComplete {
		if err := s.repo.UpdateMissionStatus(tx, target.MissionID, true); err != nil {
			return err
		}
	}

	return tx.Commit()
}
