package repositories

import (
	"context"

	"gorm.io/gorm"

	"github.com/suryateja1698/fantasy-be/pkg/models"
)

type GameRepository interface {
	GetGameweeksWithFixtures(ctx context.Context) ([]models.Gameweek, error)
	GetPlayersWithStats(ctx context.Context) ([]PlayerWithStats, error)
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

func (r *gameRepository) GetPlayersWithStats(ctx context.Context) ([]PlayerWithStats, error) {
	var players []PlayerWithStats
	
	// Query to get players, preloading RealTeam is tricky with raw SQL, so we'll use GORM's capabilities
	err := r.db.WithContext(ctx).
		Model(&models.Player{}).
		Select("players.*, COUNT(pgs.id) as matches_played, COALESCE(SUM(pgs.points), 0) as calculated_total_points").
		Joins("LEFT JOIN player_gameweek_stats pgs ON players.id = pgs.player_id AND pgs.minutes_played > 0").
		Preload("RealTeam").
		Group("players.id").
		Order("calculated_total_points DESC").
		Find(&players).Error

	return players, err
}
