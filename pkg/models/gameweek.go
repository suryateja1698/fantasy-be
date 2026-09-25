package models

import "time"

// Gameweek represents a matchweek in the season.
type Gameweek struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"not null;unique" json:"name"` // e.g., "Gameweek 1"
	DeadlineTime time.Time `gorm:"not null" json:"deadline_time"`
	StartTime    time.Time `gorm:"not null;default:CURRENT_TIMESTAMP" json:"start_time"`
	EndTime      time.Time `gorm:"not null;default:CURRENT_TIMESTAMP" json:"end_time"`
	IsFinished   bool      `gorm:"default:false" json:"is_finished"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Fixtures     []Fixture `json:"fixtures,omitempty"`
}
