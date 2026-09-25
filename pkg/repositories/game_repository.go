package repositories

import (
	"context"

	"gorm.io/gorm"

	"github.com/suryateja1698/fantasy-be/pkg/models"
)

type GameRepository interface {
	GetGameweeksWithFixtures(ctx context.Context) ([]models.Gameweek, error)
	GetPlayersWithStats(ctx context.Context, position string, club string) ([]PlayerWithStats, error)
	GetClubs(ctx context.Context) ([]models.RealTeam, error)
}

type PlayerWithStats struct {
	models.Player
	MatchesPlayed         int
	CalculatedTotalPoints int
}

type gameRepository struct {
	db *gorm.DB
}

func NewGameRepository(db *gorm.DB) GameRepository {
	return &gameRepository{db: db}
}

func (r *gameRepository) GetGameweeksWithFixtures(ctx context.Context) ([]models.Gameweek, error) {
	var gameweeks []models.Gameweek
	err := r.db.WithContext(ctx).
		Preload("Fixtures").
		Preload("Fixtures.HomeTeam").
		Preload("Fixtures.AwayTeam").
		Order("id ASC").
		Find(&gameweeks).Error
	return gameweeks, err
}

func (r *gameRepository) GetPlayersWithStats(ctx context.Context, position string, club string) ([]PlayerWithStats, error) {
	var players []PlayerWithStats
	
	query := r.db.WithContext(ctx).
		Model(&models.Player{}).
		Select("players.*, COUNT(pgs.id) as matches_played, COALESCE(SUM(pgs.points), 0) as calculated_total_points").
		Joins("LEFT JOIN player_gameweek_stats pgs ON players.id = pgs.player_id AND pgs.minutes_played > 0").
		Preload("RealTeam")

	if position != "" && position != "All Positions" {
		query = query.Where("players.position = ?", position)
	}

	if club != "" && club != "All Clubs" {
		query = query.Joins("JOIN real_teams rt ON players.real_team_id = rt.id").Where("rt.name = ?", club)
	}

	err := query.Group("players.id").
		Order("calculated_total_points DESC").
		Find(&players).Error

	return players, err
}

func (r *gameRepository) GetClubs(ctx context.Context) ([]models.RealTeam, error) {
	var clubs []models.RealTeam
	err := r.db.WithContext(ctx).Order("name ASC").Find(&clubs).Error
	return clubs, err
}
