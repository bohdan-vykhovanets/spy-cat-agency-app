package models

import "time"

type Target struct {
	ID        string    `json:"id" db:"id"`
	MissionID string    `json:"missionId" db:"mission_id"`
	Name      string    `json:"name" db:"name"`
	Country   string    `json:"country" db:"country"`
	Notes     string    `json:"notes" db:"notes"`
	Completed bool      `json:"completed" db:"completed"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}
