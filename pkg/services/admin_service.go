package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/suryateja1698/fantasy-be/pkg/models"
	"github.com/suryateja1698/fantasy-be/pkg/repositories"
	"gorm.io/gorm"
)

type AdminService interface {
	CreatePlayer(ctx context.Context, player *models.Player) (*models.Player, error)
	UpdatePlayer(ctx context.Context, id string, player *models.Player) (*models.Player, error)
	DeletePlayer(ctx context.Context, id string) error
	CreateGameweek(ctx context.Context, gw *models.Gameweek) (*models.Gameweek, error)
	UpdateGameweek(ctx context.Context, id string, gw *models.Gameweek) (*models.Gameweek, error)
	CreateFixture(ctx context.Context, fixture *models.Fixture) (*models.Fixture, error)
	UpdateFixture(ctx context.Context, id string, fixture *models.Fixture) (*models.Fixture, error)
	CreateRealTeam(ctx context.Context, team *models.RealTeam) (*models.RealTeam, error)
	GetFixtureStats(ctx context.Context, fixtureID string) ([]models.PlayerGameweekStat, error)
	SaveFixtureStats(ctx context.Context, stats []models.PlayerGameweekStat) error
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

func (s *adminService) DeletePlayer(ctx context.Context, id string) error {
	if err := s.repo.DeletePlayer(ctx, id); err != nil {
		level.Error(s.logger).Log("msg", "Failed to delete player", "err", err, "id", id)
		return err
	}
	return nil
}

func (s *adminService) validateGameweekTimeline(ctx context.Context, gw *models.Gameweek) error {
	matched, _ := regexp.MatchString(`^Gameweek \d+$`, gw.Name)
	if !matched {
		return errors.New("gameweek name must be in format 'Gameweek <number>'")
	}

	// 1. Self-Consistency checks
	if !gw.StartTime.Before(gw.EndTime) {
		return errors.New("start time must be before end time")
	}
	if !gw.DeadlineTime.Before(gw.StartTime) && !gw.DeadlineTime.Equal(gw.StartTime) {
		return errors.New("deadline time must be before or equal to start time")
	}

	// 2. Parse Gameweek Number
	var num int
	fmt.Sscanf(gw.Name, "Gameweek %d", &num)

	if gw.ID == 0 {
		// Creating: Strict sequential append-only
		latestGw, err := s.repo.GetLatestGameweek(ctx)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("internal server error fetching latest gameweek")
		}
		if latestGw != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			if !gw.StartTime.After(latestGw.EndTime) {
				return errors.New("new gameweek must start after the end time of the latest gameweek")
			}
			var latestNum int
			fmt.Sscanf(latestGw.Name, "Gameweek %d", &latestNum)
			if num != latestNum+1 {
				return fmt.Errorf("gameweek name must be 'Gameweek %d' to follow the sequence", latestNum+1)
			}
		} else {
			if num != 1 {
				return errors.New("first gameweek must be 'Gameweek 1'")
			}
		}
	} else {
		// Updating: General overlap check
		hasOverlap, err := s.repo.CheckGameweekOverlap(ctx, gw.ID, gw.StartTime, gw.EndTime)
		if err != nil {
			return errors.New("internal server error checking gameweek overlap")
		}
		if hasOverlap {
			return errors.New("gameweek times overlap with an existing gameweek")
		}
	}

	return nil
}

func (s *adminService) CreateGameweek(ctx context.Context, gw *models.Gameweek) (*models.Gameweek, error) {
	if err := s.validateGameweekTimeline(ctx, gw); err != nil {
		level.Error(s.logger).Log("msg", "Validation failed for create gameweek", "err", err)
		return nil, err
	}
	if err := s.repo.CreateGameweek(ctx, gw); err != nil {
		level.Error(s.logger).Log("msg", "Failed to create gameweek", "err", err)
		return nil, err
	}
	return gw, nil
}

func (s *adminService) UpdateGameweek(ctx context.Context, id string, gw *models.Gameweek) (*models.Gameweek, error) {
	if err := s.validateGameweekTimeline(ctx, gw); err != nil {
		level.Error(s.logger).Log("msg", "Validation failed for update gameweek", "err", err)
		return nil, err
	}
	if err := s.repo.UpdateGameweek(ctx, id, gw); err != nil {
		level.Error(s.logger).Log("msg", "Failed to update gameweek", "err", err, "id", id)
		return nil, err
	}
	return gw, nil
}

func (s *adminService) validateFixtureKickoffTime(ctx context.Context, fixture *models.Fixture) error {
	gw, err := s.repo.GetGameweekByID(ctx, fixture.GameweekID)
	if err != nil {
		return errors.New("failed to fetch gameweek")
	}
	if fixture.KickoffTime.Before(gw.StartTime) || fixture.KickoffTime.After(gw.EndTime) {
		return errors.New("fixture kickoff time must be between gameweek start time and end time")
	}
	return nil
}

func (s *adminService) CreateFixture(ctx context.Context, fixture *models.Fixture) (*models.Fixture, error) {
	if err := s.validateFixtureKickoffTime(ctx, fixture); err != nil {
		level.Error(s.logger).Log("msg", "Validation failed for fixture kickoff time", "err", err)
		return nil, err
	}
	if err := s.repo.CreateFixture(ctx, fixture); err != nil {
		level.Error(s.logger).Log("msg", "Failed to create fixture", "err", err)
		return nil, err
	}
	return fixture, nil
}

func (s *adminService) UpdateFixture(ctx context.Context, id string, fixture *models.Fixture) (*models.Fixture, error) {
	existing, err := s.repo.GetFixtureByID(ctx, id)
	if err != nil {
		level.Error(s.logger).Log("msg", "Failed to find fixture to update", "err", err, "id", id)
		return nil, err
	}

	if fixture.GameweekID == 0 {
		fixture.GameweekID = existing.GameweekID
	}
	if fixture.HomeTeamID == 0 {
		fixture.HomeTeamID = existing.HomeTeamID
	}
	if fixture.AwayTeamID == 0 {
		fixture.AwayTeamID = existing.AwayTeamID
	}
	if fixture.KickoffTime.IsZero() {
		fixture.KickoffTime = existing.KickoffTime
	}

	if !fixture.KickoffTime.Equal(existing.KickoffTime) || fixture.GameweekID != existing.GameweekID {
		if err := s.validateFixtureKickoffTime(ctx, fixture); err != nil {
			level.Error(s.logger).Log("msg", "Validation failed for fixture kickoff time", "err", err)
			return nil, err
		}
	}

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

func (s *adminService) GetFixtureStats(ctx context.Context, fixtureID string) ([]models.PlayerGameweekStat, error) {
	stats, err := s.repo.GetFixtureStats(ctx, fixtureID)
	if err != nil {
		level.Error(s.logger).Log("msg", "Failed to get fixture stats", "err", err, "fixtureID", fixtureID)
		return nil, err
	}
	return stats, nil
}

func (s *adminService) SaveFixtureStats(ctx context.Context, stats []models.PlayerGameweekStat) error {
	if err := s.repo.SaveFixtureStats(ctx, stats); err != nil {
		level.Error(s.logger).Log("msg", "Failed to save fixture stats", "err", err)
		return err
	}
	return nil
}
