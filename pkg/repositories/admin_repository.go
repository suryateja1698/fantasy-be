package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/suryateja1698/fantasy-be/pkg/models"
	"gorm.io/gorm"
)

type AdminRepository interface {
	CreatePlayer(ctx context.Context, player *models.Player) error
	UpdatePlayer(ctx context.Context, id string, player *models.Player) error
	DeletePlayer(ctx context.Context, id string) error
	CreateGameweek(ctx context.Context, gw *models.Gameweek) error
	UpdateGameweek(ctx context.Context, id string, gw *models.Gameweek) error
	GetFixtureByID(ctx context.Context, id string) (*models.Fixture, error)
	CreateFixture(ctx context.Context, fixture *models.Fixture) error
	UpdateFixture(ctx context.Context, id string, fixture *models.Fixture) error
	CreateRealTeam(ctx context.Context, team *models.RealTeam) error
	GetLatestGameweek(ctx context.Context) (*models.Gameweek, error)
	GetGameweekByID(ctx context.Context, id uint) (*models.Gameweek, error)
	CheckGameweekOverlap(ctx context.Context, id uint, start time.Time, end time.Time) (bool, error)
	GetFixtureStats(ctx context.Context, fixtureID string) ([]models.PlayerGameweekStat, error)
	SaveFixtureStats(ctx context.Context, stats []models.PlayerGameweekStat) error
}

type adminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepository{db: db}
}

func (r *adminRepository) CreatePlayer(ctx context.Context, player *models.Player) error {
	return r.db.WithContext(ctx).Create(player).Error
}

func (r *adminRepository) UpdatePlayer(ctx context.Context, id string, player *models.Player) error {
	var p models.Player
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		return err
	}
	player.ID = p.ID // Ensure we keep the original ID
	return r.db.WithContext(ctx).Save(player).Error
}

func (r *adminRepository) DeletePlayer(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.Player{}, id).Error
}

func (r *adminRepository) CreateGameweek(ctx context.Context, gw *models.Gameweek) error {
	return r.db.WithContext(ctx).Create(gw).Error
}

func (r *adminRepository) UpdateGameweek(ctx context.Context, id string, gw *models.Gameweek) error {
	var g models.Gameweek
	if err := r.db.WithContext(ctx).First(&g, id).Error; err != nil {
		return err
	}
	gw.ID = g.ID
	return r.db.WithContext(ctx).Save(gw).Error
}

func (r *adminRepository) GetFixtureByID(ctx context.Context, id string) (*models.Fixture, error) {
	var f models.Fixture
	if err := r.db.WithContext(ctx).First(&f, id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *adminRepository) CreateFixture(ctx context.Context, fixture *models.Fixture) error {
	return r.db.WithContext(ctx).Create(fixture).Error
}

func (r *adminRepository) UpdateFixture(ctx context.Context, id string, fixture *models.Fixture) error {
	var f models.Fixture
	if err := r.db.WithContext(ctx).First(&f, id).Error; err != nil {
		return err
	}
	fixture.ID = f.ID
	fixture.CreatedAt = f.CreatedAt
	if fixture.GameweekID == 0 {
		fixture.GameweekID = f.GameweekID
	}
	if fixture.HomeTeamID == 0 {
		fixture.HomeTeamID = f.HomeTeamID
	}
	if fixture.AwayTeamID == 0 {
		fixture.AwayTeamID = f.AwayTeamID
	}
	if fixture.KickoffTime.IsZero() {
		fixture.KickoffTime = f.KickoffTime
	}
	return r.db.WithContext(ctx).Save(fixture).Error
}

func (r *adminRepository) CreateRealTeam(ctx context.Context, team *models.RealTeam) error {
	return r.db.WithContext(ctx).Create(team).Error
}

func (r *adminRepository) GetLatestGameweek(ctx context.Context) (*models.Gameweek, error) {
	var gw models.Gameweek
	err := r.db.WithContext(ctx).Order("end_time DESC").First(&gw).Error
	return &gw, err
}

func (r *adminRepository) GetGameweekByID(ctx context.Context, id uint) (*models.Gameweek, error) {
	var gw models.Gameweek
	err := r.db.WithContext(ctx).First(&gw, id).Error
	return &gw, err
}

func (r *adminRepository) CheckGameweekOverlap(ctx context.Context, id uint, start time.Time, end time.Time) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&models.Gameweek{}).
		Where("id != ?", id).
		Where("start_time < ? AND end_time > ?", end, start)

	err := query.Count(&count).Error
	return count > 0, err
}

func (r *adminRepository) GetFixtureStats(ctx context.Context, fixtureID string) ([]models.PlayerGameweekStat, error) {
	var stats []models.PlayerGameweekStat
	err := r.db.WithContext(ctx).Preload("Player").Where("fixture_id = ?", fixtureID).Find(&stats).Error
	return stats, err
}

func (r *adminRepository) SaveFixtureStats(ctx context.Context, stats []models.PlayerGameweekStat) error {
	// Upsert stats: use Save which updates if primary key is non-zero, creates if zero.
	// Wait, we need to make sure we don't duplicate. We can just use gorm.Clauses(clause.OnConflict{UpdateAll: true}).Create(&stats)
	// But let's keep it simple: we can loop and save, or use Save for all.
	// We'll iterate and update/create based on PlayerID and FixtureID.

	for _, stat := range stats {
		var player models.Player
		if err := r.db.WithContext(ctx).First(&player, stat.PlayerID).Error; err != nil {
			return err
		}
		if stat.CleanSheet && player.Position != "DEF" && player.Position != "GK" {
			return fmt.Errorf("clean sheet is only applicable to defenders and goalkeepers, player %s is %s", player.Name, player.Position)
		}
		if stat.Saves > 0 && player.Position != "GK" {
			return fmt.Errorf("saves are only applicable to goalkeepers, player %s is %s", player.Name, player.Position)
		}

		// Calculate points
		stat.CalculatePoints(player.Position)

		var existing models.PlayerGameweekStat
		err := r.db.WithContext(ctx).Where("fixture_id = ? AND player_id = ?", stat.FixtureID, stat.PlayerID).First(&existing).Error
		if err == nil {
			stat.ID = existing.ID
			r.db.WithContext(ctx).Save(&stat)
		} else {
			r.db.WithContext(ctx).Create(&stat)
		}

		// Update total points for the player
		var totalPoints int
		r.db.WithContext(ctx).Model(&models.PlayerGameweekStat{}).Where("player_id = ?", stat.PlayerID).Select("COALESCE(SUM(points), 0)").Scan(&totalPoints)
		r.db.WithContext(ctx).Model(&models.Player{}).Where("id = ?", stat.PlayerID).Update("total_points", totalPoints)
	}
	return nil
}
