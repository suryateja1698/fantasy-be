package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/suryateja1698/fantasy-be/pkg/models"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or error loading, continuing with env variables")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL must be set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to db", err)
	}

	fmt.Println("Running migrations...")
	db.AutoMigrate(
		&models.RealTeam{},
		&models.Player{},
		&models.Gameweek{},
		&models.Fixture{},
		&models.PlayerGameweekStat{},
	)

	fmt.Println("Seeding database...")

	// 1. Clear existing seed data (optional, but good for idempotency during dev)
	db.Exec("DELETE FROM player_gameweek_stats")
	db.Exec("DELETE FROM fixtures")
	db.Exec("DELETE FROM players")
	db.Exec("DELETE FROM gameweeks")
	db.Exec("DELETE FROM real_teams")

	// 2. Seed Real Teams
	teams := []models.RealTeam{
		{Name: "Real Madrid", ShortName: "RMA", LogoURL: "https://dummyimage.com/100x100/fff/000&text=RMA"},
		{Name: "Barcelona", ShortName: "BAR", LogoURL: "https://dummyimage.com/100x100/a00/00a&text=BAR"},
		{Name: "Atletico Madrid", ShortName: "ATM", LogoURL: "https://dummyimage.com/100x100/f00/fff&text=ATM"},
		{Name: "Bayern Munich", ShortName: "BAY", LogoURL: "https://dummyimage.com/100x100/f00/fff&text=BAY"},
		{Name: "Liverpool", ShortName: "LIV", LogoURL: "https://dummyimage.com/100x100/f00/fff&text=LIV"},
		{Name: "Manchester United", ShortName: "MUN", LogoURL: "https://dummyimage.com/100x100/f00/fff&text=MUN"},
		{Name: "Ajax", ShortName: "AJA", LogoURL: "https://dummyimage.com/100x100/f00/fff&text=AJA"},
	}

	for i := range teams {
		db.Create(&teams[i])
	}
	fmt.Println("Seeded Real Teams")

	// 3. Seed Players
	players := []models.Player{
		// Real Madrid
		{Name: "Vinicius Junior", RealTeamID: teams[0].ID, Position: "FWD", Price: 11.0, IsActive: true},
		{Name: "Jude Bellingham", RealTeamID: teams[0].ID, Position: "MID", Price: 10.5, IsActive: true},
		{Name: "Thibaut Courtois", RealTeamID: teams[0].ID, Position: "GK", Price: 6.0, IsActive: true},
		
		// Barcelona
		{Name: "Robert Lewandowski", RealTeamID: teams[1].ID, Position: "FWD", Price: 10.0, IsActive: true},
		{Name: "Lamine Yamal", RealTeamID: teams[1].ID, Position: "MID", Price: 8.0, IsActive: true},
		{Name: "Marc-Andre ter Stegen", RealTeamID: teams[1].ID, Position: "GK", Price: 5.5, IsActive: true},
		
		// Atletico Madrid
		{Name: "Antoine Griezmann", RealTeamID: teams[2].ID, Position: "FWD", Price: 9.0, IsActive: true},
		{Name: "Jan Oblak", RealTeamID: teams[2].ID, Position: "GK", Price: 5.5, IsActive: true},
		
		// Bayern Munich
		{Name: "Harry Kane", RealTeamID: teams[3].ID, Position: "FWD", Price: 11.0, IsActive: true},
		{Name: "Jamal Musiala", RealTeamID: teams[3].ID, Position: "MID", Price: 9.0, IsActive: true},
		
		// Liverpool
		{Name: "Mohamed Salah", RealTeamID: teams[4].ID, Position: "MID", Price: 12.5, IsActive: true},
		{Name: "Virgil van Dijk", RealTeamID: teams[4].ID, Position: "DEF", Price: 6.0, IsActive: true},
		
		// Manchester United
		{Name: "Bruno Fernandes", RealTeamID: teams[5].ID, Position: "MID", Price: 8.5, IsActive: true},
		{Name: "Marcus Rashford", RealTeamID: teams[5].ID, Position: "MID", Price: 7.0, IsActive: true},
		
		// Ajax
		{Name: "Steven Bergwijn", RealTeamID: teams[6].ID, Position: "FWD", Price: 7.0, IsActive: true},
		{Name: "Brian Brobbey", RealTeamID: teams[6].ID, Position: "FWD", Price: 6.5, IsActive: true},
	}

	for i := range players {
		db.Create(&players[i])
	}
	fmt.Println("Seeded Players")

	// 4. Seed Gameweeks
	now := time.Now()
	gameweeks := []models.Gameweek{
		{
			Name:         "Gameweek 1",
			DeadlineTime: now.Add(7 * 24 * time.Hour),
			StartTime:    now.Add(9 * 24 * time.Hour),
			EndTime:      now.Add(9 * 24 * time.Hour).Add(8 * time.Hour),
			IsFinished:   false,
		},
		{
			Name:         "Gameweek 2",
			DeadlineTime: now.Add(14 * 24 * time.Hour),
			StartTime:    now.Add(16 * 24 * time.Hour),
			EndTime:      now.Add(16 * 24 * time.Hour).Add(8 * time.Hour),
			IsFinished:   false,
		},
		{
			Name:         "Gameweek 3",
			DeadlineTime: now.Add(21 * 24 * time.Hour),
			StartTime:    now.Add(23 * 24 * time.Hour),
			EndTime:      now.Add(23 * 24 * time.Hour).Add(8 * time.Hour),
			IsFinished:   false,
		},
		{
			Name:         "Gameweek 4",
			DeadlineTime: now.Add(28 * 24 * time.Hour),
			StartTime:    now.Add(30 * 24 * time.Hour),
			EndTime:      now.Add(30 * 24 * time.Hour).Add(8 * time.Hour),
			IsFinished:   false,
		},
	}

	for i := range gameweeks {
		db.Create(&gameweeks[i])
	}
	fmt.Println("Seeded Gameweeks")

	// 5. Seed Fixtures
	var fixtures []models.Fixture
	
	// Seed fixtures only for the 1st gameweek
	gw := gameweeks[0]
	fixtures = append(fixtures, models.Fixture{
		GameweekID:  gw.ID,
		HomeTeamID:  teams[0].ID, // RMA
		AwayTeamID:  teams[1].ID, // BAR
		KickoffTime: gw.StartTime.Add(2 * time.Hour),
		IsFinished:  false,
	})
	fixtures = append(fixtures, models.Fixture{
		GameweekID:  gw.ID,
		HomeTeamID:  teams[2].ID, // ATM
		AwayTeamID:  teams[3].ID, // BAY
		KickoffTime: gw.StartTime.Add(4 * time.Hour),
		IsFinished:  false,
	})
	fixtures = append(fixtures, models.Fixture{
		GameweekID:  gw.ID,
		HomeTeamID:  teams[4].ID, // LIV
		AwayTeamID:  teams[5].ID, // MUN
		KickoffTime: gw.StartTime.Add(6 * time.Hour),
		IsFinished:  false,
	})

	for i := range fixtures {
		db.Create(&fixtures[i])
	}
	fmt.Println("Seeded Fixtures")

	fmt.Println("Seeding complete!")
}
