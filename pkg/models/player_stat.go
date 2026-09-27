package models

import "time"

// PlayerGameweekStat tracks a player's points and stats for a specific gameweek/fixture.
type PlayerGameweekStat struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	PlayerID      uint      `gorm:"not null" json:"player_id"`
	Player        Player    `gorm:"foreignKey:PlayerID" json:"player,omitempty"`
	GameweekID    uint      `gorm:"not null" json:"gameweek_id"`
	Gameweek      Gameweek  `gorm:"foreignKey:GameweekID" json:"gameweek,omitempty"`
	FixtureID     uint      `gorm:"not null" json:"fixture_id"`
	Fixture       Fixture   `gorm:"foreignKey:FixtureID" json:"fixture,omitempty"`
	MinutesPlayed int       `gorm:"default:0" json:"minutes_played"`
	Goals         int       `gorm:"default:0" json:"goals"`
	Assists       int       `gorm:"default:0" json:"assists"`
	KeyPasses     int       `gorm:"default:0" json:"key_passes"`
	Tackles       int       `gorm:"default:0" json:"tackles"`
	CleanSheet    bool      `gorm:"default:false" json:"clean_sheet"`
	YellowCards   int       `gorm:"default:0" json:"yellow_cards"`
	RedCards      int       `gorm:"default:0" json:"red_cards"`
	Saves         int       `gorm:"default:0" json:"saves"`
	Points        int       `gorm:"default:0" json:"points"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
