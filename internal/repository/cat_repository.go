package repository

import (
	"database/sql"

	"github.com/bohdan-vykhovanets/spy-cat-agency-app/internal/models"
)

type CatRepository interface {
	Create(cat models.Cat) (models.Cat, error)
	GetAll() ([]models.Cat, error)
	GetByID(id string) (models.Cat, error)
	UpdateSalary(id string, salary float64) error
	Delete(id string) error
}

func NewCatRepository(db *sql.DB) CatRepository {
	return &postgresCatRepository{db: db}
}

type postgresCatRepository struct {
	db *sql.DB
}

func (r *postgresCatRepository) Create(cat models.Cat) (models.Cat, error) {
	query := `
		INSERT INTO cats (name, experience_years, breed, salary)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(query, cat.Name, cat.ExperienceYears, cat.Breed, cat.Salary).Scan(&cat.ID, &cat.CreatedAt, &cat.UpdatedAt)
	return cat, err
}

func (r *postgresCatRepository) GetAll() ([]models.Cat, error) {
	query := `SELECT id, name, experience_years, breed, salary, created_at, updated_at FROM cats`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []models.Cat
	for rows.Next() {
		var cat models.Cat
		if err := rows.Scan(&cat.ID, &cat.Name, &cat.ExperienceYears, &cat.Breed, &cat.Salary, &cat.CreatedAt, &cat.UpdatedAt); err != nil {
			return nil, err
		}
		cats = append(cats, cat)
	}
	return cats, nil
}

func (r *postgresCatRepository) GetByID(id string) (models.Cat, error) {
	var cat models.Cat
	query := `SELECT id, name, experience_years, breed, salary, created_at, updated_at FROM cats WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&cat.ID, &cat.Name, &cat.ExperienceYears, &cat.Breed, &cat.Salary, &cat.CreatedAt, &cat.UpdatedAt)
	return cat, err
}

func (r *postgresCatRepository) UpdateSalary(id string, salary float64) error {
	query := `UPDATE cats SET salary = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.db.Exec(query, salary, id)
	return err
}

func (r *postgresCatRepository) Delete(id string) error {
	query := `DELETE FROM cats WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
