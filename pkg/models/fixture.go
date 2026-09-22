package models

import "time"

// Fixture represents a football match between two real teams in a specific gameweek.
type Fixture struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	GameweekID  uint      `gorm:"not null" json:"gameweek_id"`
	Gameweek    Gameweek  `gorm:"foreignKey:GameweekID" json:"gameweek,omitempty"`
	HomeTeamID  uint      `gorm:"not null" json:"home_team_id"`
	HomeTeam    RealTeam  `gorm:"foreignKey:HomeTeamID" json:"home_team,omitempty"`
	AwayTeamID  uint      `gorm:"not null" json:"away_team_id"`
	AwayTeam    RealTeam  `gorm:"foreignKey:AwayTeamID" json:"away_team,omitempty"`
	KickoffTime time.Time `gorm:"not null" json:"kickoff_time"`
	HomeScore   int       `gorm:"default:0" json:"home_score"`
	AwayScore   int       `gorm:"default:0" json:"away_score"`
	IsFinished  bool      `gorm:"default:false" json:"is_finished"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
