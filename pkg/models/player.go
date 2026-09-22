package models

import "time"

// Player represents a real-world football player.
type Player struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Name       string    `gorm:"not null" json:"name"`
	RealTeamID uint      `gorm:"not null" json:"real_team_id"`
	RealTeam   RealTeam  `gorm:"foreignKey:RealTeamID" json:"real_team,omitempty"`
	Position   string    `gorm:"not null" json:"position"` // GK, DEF, MID, FWD
	Price      float64   `gorm:"not null" json:"price"`    // e.g., 12.5 (millions)
	TotalPoints int      `gorm:"default:0" json:"total_points"`
	IsActive   bool      `gorm:"default:true" json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
