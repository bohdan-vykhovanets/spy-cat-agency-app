package models

import (
	"time"
)

type Cat struct {
	ID              string    `json:"id" db:"id"`
	Name            string    `json:"name" db:"name"`
	ExperienceYears int       `json:"experienceYears" db:"experience_years"`
	Breed           string    `json:"breed" db:"breed"`
	Salary          float64   `json:"salary" db:"salary"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}
