package repository

import (
	"database/sql"

	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/models"
	"github.com/lib/pq"
)

type Querier interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	Query(query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

type MissionRepository interface {
	BeginTx() (*sql.Tx, error)
	GetMissionByID(q Querier, id string) (*models.Mission, error)
	GetAllMissions(q Querier) ([]models.Mission, error)
	GetTargetsForMissions(q Querier, missionIDs []string) ([]models.Target, error)
	GetTargetByID(q Querier, id string) (*models.Target, error)
	GetTargetsByMissionID(q Querier, missionID string) ([]models.Target, error)
	IsCatOnActiveMission(q Querier, catID, currentMissionID string) (bool, error)
	CreateMission(q Querier, mission *models.Mission) error
	CreateTarget(q Querier, target *models.Target) error
	DeleteMission(q Querier, id string) error
	DeleteTarget(q Querier, id string) error
	AssignCatToMission(q Querier, missionID, catID string) error
	UpdateTargetNotes(q Querier, targetID, notes string) error
	UpdateTargetStatus(q Querier, targetID string, status bool) error
	UpdateMissionStatus(q Querier, missionID string, status bool) error
}

type postgresMissionRepository struct {
	db *sql.DB
}

func NewMissionRepository(db *sql.DB) MissionRepository {
	return &postgresMissionRepository{db: db}
}

func (r *postgresMissionRepository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}

func (r *postgresMissionRepository) GetMissionByID(q Querier, id string) (*models.Mission, error) {
	var mission models.Mission
	query := `SELECT id, cat_id, completed, created_at, updated_at FROM missions WHERE id = $1`
	err := q.QueryRow(query, id).Scan(&mission.ID, &mission.CatID, &mission.Completed, &mission.CreatedAt, &mission.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &mission, nil
}

func (r *postgresMissionRepository) GetAllMissions(q Querier) ([]models.Mission, error) {
	query := `
		SELECT
			m.id, m.cat_id, m.completed, m.created_at, m.updated_at,
			c.id, c.name, c.years_of_experience, c.breed, c.salary
		FROM missions m
		LEFT JOIN cats c ON m.cat_id = c.id
		ORDER BY m.created_at DESC
	`
	rows, err := q.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	missions := []models.Mission{}
	for rows.Next() {
		var mission models.Mission
		var cat models.Cat
		var catID, catName, catBreed sql.NullString
		var catExp sql.NullInt32
		var catSalary sql.NullFloat64

		err := rows.Scan(
			&mission.ID, &mission.CatID, &mission.Completed, &mission.CreatedAt, &mission.UpdatedAt,
			&catID, &catName, &catExp, &catBreed, &catSalary,
		)
		if err != nil {
			return nil, err
		}

		if catID.Valid {
			cat.ID = catID.String
			cat.Name = catName.String
			cat.ExperienceYears = int(catExp.Int32)
			cat.Breed = catBreed.String
			cat.Salary = catSalary.Float64
			mission.Cat = &cat
		}
		missions = append(missions, mission)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return missions, nil
}

func (r *postgresMissionRepository) GetTargetsForMissions(q Querier, missionIDs []string) ([]models.Target, error) {
	query := `SELECT id, mission_id, name, country, notes, completed FROM targets WHERE mission_id = ANY($1)`
	rows, err := q.Query(query, pq.Array(missionIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []models.Target
	for rows.Next() {
		var target models.Target
		if err := rows.Scan(&target.ID, &target.MissionID, &target.Name, &target.Country, &target.Notes, &target.Completed); err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return targets, nil
}

func (r *postgresMissionRepository) GetTargetByID(q Querier, id string) (*models.Target, error) {
	var target models.Target
	query := `SELECT id, mission_id, name, country, notes, completed FROM targets WHERE id = $1`
	err := q.QueryRow(query, id).Scan(&target.ID, &target.MissionID, &target.Name, &target.Country, &target.Notes, &target.Completed)
	return &target, err
}

func (r *postgresMissionRepository) GetTargetsByMissionID(q Querier, missionID string) ([]models.Target, error) {
	query := `SELECT id, mission_id, name, country, notes, completed FROM targets WHERE mission_id = $1`
	rows, err := q.Query(query, missionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []models.Target
	for rows.Next() {
		var target models.Target
		if err := rows.Scan(&target.ID, &target.MissionID, &target.Name, &target.Country, &target.Notes, &target.Completed); err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}
	return targets, nil
}

func (r *postgresMissionRepository) IsCatOnActiveMission(q Querier, catID, currentMissionID string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM missions WHERE cat_id = $1 AND completed = FALSE AND id != $2)`
	err := q.QueryRow(query, catID, currentMissionID).Scan(&exists)
	return exists, err
}

func (r *postgresMissionRepository) CreateMission(q Querier, mission *models.Mission) error {
	query := `INSERT INTO missions DEFAULT VALUES RETURNING id, created_at, updated_at`
	return q.QueryRow(query).Scan(&mission.ID, &mission.CreatedAt, &mission.UpdatedAt)
}

func (r *postgresMissionRepository) CreateTarget(q Querier, target *models.Target) error {
	query := `INSERT INTO targets (mission_id, name, country, notes) VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`
	return q.QueryRow(query, target.MissionID, target.Name, target.Country, target.Notes).Scan(&target.ID, &target.CreatedAt, &target.UpdatedAt)
}

func (r *postgresMissionRepository) DeleteMission(q Querier, id string) error {
	_, err := q.Exec(`DELETE FROM missions WHERE id = $1`, id)
	return err
}

func (r *postgresMissionRepository) DeleteTarget(q Querier, id string) error {
	_, err := q.Exec(`DELETE FROM targets WHERE id = $1`, id)
	return err
}

func (r *postgresMissionRepository) AssignCatToMission(q Querier, missionID, catID string) error {
	query := `UPDATE missions SET cat_id = $1, updated_at = NOW() WHERE id = $2`
	_, err := q.Exec(query, catID, missionID)
	return err
}

func (r *postgresMissionRepository) UpdateTargetNotes(q Querier, targetID, notes string) error {
	query := `UPDATE targets SET notes = $1, updated_at = NOW() WHERE id = $2`
	_, err := q.Exec(query, notes, targetID)
	return err
}

func (r *postgresMissionRepository) UpdateTargetStatus(q Querier, targetID string, status bool) error {
	query := `UPDATE targets SET completed = $1, updated_at = NOW() WHERE id = $2`
	_, err := q.Exec(query, status, targetID)
	return err
}

func (r *postgresMissionRepository) UpdateMissionStatus(q Querier, missionID string, status bool) error {
	query := `UPDATE missions SET completed = $1, updated_at = NOW() WHERE id = $2`
	_, err := q.Exec(query, status, missionID)
	return err
}
