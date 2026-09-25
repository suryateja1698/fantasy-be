package repositories

import (
	"context"

	"github.com/suryateja1698/fantasy-be/pkg/models"
	"gorm.io/gorm"
)

type AdminRepository interface {
	CreatePlayer(ctx context.Context, player *models.Player) error
	UpdatePlayer(ctx context.Context, id string, player *models.Player) error
	CreateGameweek(ctx context.Context, gw *models.Gameweek) error
	UpdateGameweek(ctx context.Context, id string, gw *models.Gameweek) error
	CreateFixture(ctx context.Context, fixture *models.Fixture) error
	UpdateFixture(ctx context.Context, id string, fixture *models.Fixture) error
	CreateRealTeam(ctx context.Context, team *models.RealTeam) error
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

func (r *adminRepository) CreateFixture(ctx context.Context, fixture *models.Fixture) error {
	return r.db.WithContext(ctx).Create(fixture).Error
}

func (r *adminRepository) UpdateFixture(ctx context.Context, id string, fixture *models.Fixture) error {
	var f models.Fixture
	if err := r.db.WithContext(ctx).First(&f, id).Error; err != nil {
		return err
	}
	fixture.ID = f.ID
	return r.db.WithContext(ctx).Save(fixture).Error
}

func (r *adminRepository) CreateRealTeam(ctx context.Context, team *models.RealTeam) error {
	return r.db.WithContext(ctx).Create(team).Error
}
