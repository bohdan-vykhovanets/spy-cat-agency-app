package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/models"
	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/repository"
)

var (
	ErrInvalidBreed = errors.New("cat breed is not valid")
)

type BreedCache struct {
	Breeds    []string
	Timestamp time.Time
	mu        sync.Mutex
}

var catBreedCache = &BreedCache{}

const cacheTTL = 10 * time.Minute

type CatService interface {
	CreateCat(cat models.Cat) (models.Cat, error)
	GetCatByID(id string) (models.Cat, error)
	ListCats() ([]models.Cat, error)
	UpdateCatSalary(id string, salary float64) error
	DeleteCat(id string) error
}

func NewCatService(repo repository.CatRepository) CatService {
	return &catService{
		repo: repo,
	}
}

type catService struct {
	repo repository.CatRepository
}

func (s *catService) CreateCat(cat models.Cat) (models.Cat, error) {
	if err := s.validateBreed(cat.Breed); err != nil {
		return models.Cat{}, err
	}
	return s.repo.Create(cat)
}

func (s *catService) GetCatByID(id string) (models.Cat, error) {
	return s.repo.GetByID(id)
}

func (s *catService) ListCats() ([]models.Cat, error) {
	return s.repo.GetAll()
}

func (s *catService) UpdateCatSalary(id string, salary float64) error {
	if salary <= 0 {
		return errors.New("salary must be a positive number")
	}
	return s.repo.UpdateSalary(id, salary)
}

func (s *catService) DeleteCat(id string) error {
	return s.repo.Delete(id)
}

func (s *catService) validateBreed(breed string) error {
	catBreedCache.mu.Lock()
	defer catBreedCache.mu.Unlock()

	if time.Since(catBreedCache.Timestamp) > cacheTTL {
		resp, err := http.Get("https://api.thecatapi.com/v1/breeds")
		if err != nil {
			return fmt.Errorf("failed to fetch breeds from TheCatAPI: %w", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		var breedsResponse []struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(body, &breedsResponse); err != nil {
			return err
		}

		catBreedCache.Breeds = nil
		for _, b := range breedsResponse {
			catBreedCache.Breeds = append(catBreedCache.Breeds, b.Name)
		}
		catBreedCache.Timestamp = time.Now()
	}

	for _, b := range catBreedCache.Breeds {
		if b == breed {
			return nil
		}
	}

	return ErrInvalidBreed
}
