package models

import "time"

type Mission struct {
	ID        string    `json:"id" db:"id"`
	CatID     *string   `json:"catId,omitempty" db:"cat_id"`
	Completed bool      `json:"completed" db:"completed"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`

	Cat     *Cat     `json:"cat,omitempty"`
	Targets []Target `json:"targets,omitempty"`
}
