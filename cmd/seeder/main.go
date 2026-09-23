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
		{Name: "Arsenal", ShortName: "ARS", LogoURL: "https://dummyimage.com/100x100/f00/fff&text=ARS"},
		{Name: "Chelsea", ShortName: "CHE", LogoURL: "https://dummyimage.com/100x100/00f/fff&text=CHE"},
		{Name: "Real Madrid", ShortName: "RMA", LogoURL: "https://dummyimage.com/100x100/fff/000&text=RMA"},
		{Name: "Barcelona", ShortName: "BAR", LogoURL: "https://dummyimage.com/100x100/a00/00a&text=BAR"},
	}

	for i := range teams {
		db.Create(&teams[i])
	}
	fmt.Println("Seeded Real Teams")

	// 3. Seed Players
	players := []models.Player{
		{Name: "Bukayo Saka", RealTeamID: teams[0].ID, Position: "MID", Price: 10.0, IsActive: true},
		{Name: "Martin Odegaard", RealTeamID: teams[0].ID, Position: "MID", Price: 8.5, IsActive: true},
		{Name: "William Saliba", RealTeamID: teams[0].ID, Position: "DEF", Price: 6.0, IsActive: true},
		{Name: "David Raya", RealTeamID: teams[0].ID, Position: "GK", Price: 5.5, IsActive: true},
		
		{Name: "Cole Palmer", RealTeamID: teams[1].ID, Position: "MID", Price: 10.5, IsActive: true},
		{Name: "Nicolas Jackson", RealTeamID: teams[1].ID, Position: "FWD", Price: 7.5, IsActive: true},
		{Name: "Levi Colwill", RealTeamID: teams[1].ID, Position: "DEF", Price: 4.5, IsActive: true},
		{Name: "Robert Sanchez", RealTeamID: teams[1].ID, Position: "GK", Price: 4.5, IsActive: true},

		{Name: "Vinicius Junior", RealTeamID: teams[2].ID, Position: "FWD", Price: 11.0, IsActive: true},
		{Name: "Jude Bellingham", RealTeamID: teams[2].ID, Position: "MID", Price: 10.5, IsActive: true},
		{Name: "Eder Militao", RealTeamID: teams[2].ID, Position: "DEF", Price: 6.0, IsActive: true},
		{Name: "Thibaut Courtois", RealTeamID: teams[2].ID, Position: "GK", Price: 6.0, IsActive: true},
		
		{Name: "Robert Lewandowski", RealTeamID: teams[3].ID, Position: "FWD", Price: 10.0, IsActive: true},
		{Name: "Lamine Yamal", RealTeamID: teams[3].ID, Position: "MID", Price: 8.0, IsActive: true},
		{Name: "Ronald Araujo", RealTeamID: teams[3].ID, Position: "DEF", Price: 5.5, IsActive: true},
		{Name: "Marc-Andre ter Stegen", RealTeamID: teams[3].ID, Position: "GK", Price: 5.5, IsActive: true},
	}

	for i := range players {
		db.Create(&players[i])
	}
	fmt.Println("Seeded Players")

	// 4. Seed Gameweeks
	gameweeks := []models.Gameweek{
		{Name: "Gameweek 1", DeadlineTime: time.Now().Add(-7 * 24 * time.Hour), IsFinished: true},
		{Name: "Gameweek 2", DeadlineTime: time.Now().Add(24 * time.Hour), IsFinished: false},
	}

	for i := range gameweeks {
		db.Create(&gameweeks[i])
	}
	fmt.Println("Seeded Gameweeks")

	// 5. Seed Fixture
	fixtures := []models.Fixture{
		{
			GameweekID:  gameweeks[0].ID,
			HomeTeamID:  teams[0].ID,
			AwayTeamID:  teams[1].ID,
			KickoffTime: time.Now().Add(-6 * 24 * time.Hour),
			HomeScore:   2,
			AwayScore:   1,
			IsFinished:  true,
		},
		{
			GameweekID:  gameweeks[0].ID,
			HomeTeamID:  teams[2].ID,
			AwayTeamID:  teams[3].ID,
			KickoffTime: time.Now().Add(-5 * 24 * time.Hour),
			HomeScore:   3,
			AwayScore:   2,
			IsFinished:  true,
		},
	}

	for i := range fixtures {
		db.Create(&fixtures[i])
	}
	fmt.Println("Seeded Fixtures")

	// 6. Seed PlayerStats (Scoring) for Gameweek 1
	// Let's say Saka scored a goal (5 pts) and played 90 mins (2 pts) = 7 pts
	// Odegaard assist (3 pts) + 90 mins (2 pts) = 5 pts
	// Palmer scored a goal (5 pts) + 90 mins (2 pts) = 7 pts
	
	stats := []models.PlayerGameweekStat{
		{
			PlayerID:      players[0].ID, // Saka
			GameweekID:    gameweeks[0].ID,
			FixtureID:     fixtures[0].ID,
			MinutesPlayed: 90,
			Goals:         1,
			Points:        7,
		},
		{
			PlayerID:      players[1].ID, // Odegaard
			GameweekID:    gameweeks[0].ID,
			FixtureID:     fixtures[0].ID,
			MinutesPlayed: 90,
			Assists:       1,
			Points:        5,
		},
		{
			PlayerID:      players[4].ID, // Palmer
			GameweekID:    gameweeks[0].ID,
			FixtureID:     fixtures[0].ID,
			MinutesPlayed: 90,
			Goals:         1,
			Points:        7,
		},
		{
			PlayerID:      players[8].ID, // Vinicius
			GameweekID:    gameweeks[0].ID,
			FixtureID:     fixtures[1].ID,
			MinutesPlayed: 90,
			Goals:         2,
			Points:        10,
		},
		{
			PlayerID:      players[9].ID, // Bellingham
			GameweekID:    gameweeks[0].ID,
			FixtureID:     fixtures[1].ID,
			MinutesPlayed: 90,
			Goals:         1,
			Points:        7,
		},
		{
			PlayerID:      players[12].ID, // Lewandowski
			GameweekID:    gameweeks[0].ID,
			FixtureID:     fixtures[1].ID,
			MinutesPlayed: 90,
			Goals:         2,
			Points:        10,
		},
	}

	for i := range stats {
		db.Create(&stats[i])
	}
	fmt.Println("Seeded Player Gameweek Stats")
	fmt.Println("Seeding complete!")
}
