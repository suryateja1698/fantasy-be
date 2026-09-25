package services

import (
	"context"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/suryateja1698/fantasy-be/pkg/models"
	"github.com/suryateja1698/fantasy-be/pkg/repositories"
)

type AdminService interface {
	CreatePlayer(ctx context.Context, player *models.Player) (*models.Player, error)
	UpdatePlayer(ctx context.Context, id string, player *models.Player) (*models.Player, error)
	CreateGameweek(ctx context.Context, gw *models.Gameweek) (*models.Gameweek, error)
	UpdateGameweek(ctx context.Context, id string, gw *models.Gameweek) (*models.Gameweek, error)
	CreateFixture(ctx context.Context, fixture *models.Fixture) (*models.Fixture, error)
	UpdateFixture(ctx context.Context, id string, fixture *models.Fixture) (*models.Fixture, error)
	CreateRealTeam(ctx context.Context, team *models.RealTeam) (*models.RealTeam, error)
}

type adminService struct {
	repo   repositories.AdminRepository
	logger log.Logger
}

func NewAdminService(repo repositories.AdminRepository, logger log.Logger) AdminService {
	return &adminService{
		repo:   repo,
		logger: logger,
	}
}

func (s *adminService) CreatePlayer(ctx context.Context, player *models.Player) (*models.Player, error) {
	if err := s.repo.CreatePlayer(ctx, player); err != nil {
		level.Error(s.logger).Log("msg", "Failed to create player", "err", err)
		return nil, err
	}
	return player, nil
}

func (s *adminService) UpdatePlayer(ctx context.Context, id string, player *models.Player) (*models.Player, error) {
	if err := s.repo.UpdatePlayer(ctx, id, player); err != nil {
		level.Error(s.logger).Log("msg", "Failed to update player", "err", err, "id", id)
		return nil, err
	}
	return player, nil
}

func (s *adminService) CreateGameweek(ctx context.Context, gw *models.Gameweek) (*models.Gameweek, error) {
	if err := s.repo.CreateGameweek(ctx, gw); err != nil {
		level.Error(s.logger).Log("msg", "Failed to create gameweek", "err", err)
		return nil, err
	}
	return gw, nil
}

func (s *adminService) UpdateGameweek(ctx context.Context, id string, gw *models.Gameweek) (*models.Gameweek, error) {
	if err := s.repo.UpdateGameweek(ctx, id, gw); err != nil {
		level.Error(s.logger).Log("msg", "Failed to update gameweek", "err", err, "id", id)
		return nil, err
	}
	return gw, nil
}

func (s *adminService) CreateFixture(ctx context.Context, fixture *models.Fixture) (*models.Fixture, error) {
	if err := s.repo.CreateFixture(ctx, fixture); err != nil {
		level.Error(s.logger).Log("msg", "Failed to create fixture", "err", err)
		return nil, err
	}
	return fixture, nil
}

func (s *adminService) UpdateFixture(ctx context.Context, id string, fixture *models.Fixture) (*models.Fixture, error) {
	if err := s.repo.UpdateFixture(ctx, id, fixture); err != nil {
		level.Error(s.logger).Log("msg", "Failed to update fixture", "err", err, "id", id)
		return nil, err
	}
	return fixture, nil
}

func (s *adminService) CreateRealTeam(ctx context.Context, team *models.RealTeam) (*models.RealTeam, error) {
	if err := s.repo.CreateRealTeam(ctx, team); err != nil {
		level.Error(s.logger).Log("msg", "Failed to create real team", "err", err)
		return nil, err
	}
	return team, nil
}
