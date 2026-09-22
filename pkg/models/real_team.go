package models

import "time"

// RealTeam represents a real-world football club.
type RealTeam struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"uniqueIndex;not null" json:"name"`
	ShortName string    `gorm:"not null" json:"short_name"`
	LogoURL   string    `json:"logo_url"` // Dummy logo url for now
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
