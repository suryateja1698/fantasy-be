package services

import (
	"context"

	"github.com/go-kit/log"

	"github.com/suryateja1698/fantasy-be/pkg/repositories"
	"github.com/suryateja1698/fantasy-be/pkg/types"
)

type GameService interface {
	GetGameweeks(ctx context.Context) (*types.GetGameweeksResponse, error)
	GetPlayers(ctx context.Context) (*types.GetPlayersResponse, error)
}

type gameService struct {
	repo   repositories.GameRepository
	logger log.Logger
}

func NewGameService(repo repositories.GameRepository, logger log.Logger) GameService {
	return &gameService{
		repo:   repo,
		logger: logger,
	}
}

func (s *gameService) GetGameweeks(ctx context.Context) (*types.GetGameweeksResponse, error) {
	gameweeks, err := s.repo.GetGameweeksWithFixtures(ctx)
	if err != nil {
		return nil, err
	}

	var res types.GetGameweeksResponse
	for _, gw := range gameweeks {
		gwRes := types.GameweekResponse{
			ID:           gw.ID,
			Name:         gw.Name,
			DeadlineTime: gw.DeadlineTime,
			IsFinished:   gw.IsFinished,
			Fixtures:     []types.FixtureResponse{},
		}
		for _, f := range gw.Fixtures {
			gwRes.Fixtures = append(gwRes.Fixtures, types.FixtureResponse{
				ID:         f.ID,
				GameweekID: f.GameweekID,
				HomeTeam: types.RealTeamResponse{
					ID:        f.HomeTeam.ID,
					Name:      f.HomeTeam.Name,
					ShortName: f.HomeTeam.ShortName,
					LogoURL:   f.HomeTeam.LogoURL,
				},
				AwayTeam: types.RealTeamResponse{
					ID:        f.AwayTeam.ID,
					Name:      f.AwayTeam.Name,
					ShortName: f.AwayTeam.ShortName,
					LogoURL:   f.AwayTeam.LogoURL,
				},
				KickoffTime: f.KickoffTime,
				HomeScore:   f.HomeScore,
				AwayScore:   f.AwayScore,
				IsFinished:  f.IsFinished,
			})
		}
		res.Gameweeks = append(res.Gameweeks, gwRes)
	}

	return &res, nil
}

func (s *gameService) GetPlayers(ctx context.Context) (*types.GetPlayersResponse, error) {
	players, err := s.repo.GetPlayersWithStats(ctx)
	if err != nil {
		return nil, err
	}

	var res types.GetPlayersResponse
	for _, p := range players {
		var avg float64
		if p.MatchesPlayed > 0 {
			avg = float64(p.CalculatedTotalPoints) / float64(p.MatchesPlayed)
		}
		res.Players = append(res.Players, types.PlayerResponse{
			ID:            p.ID,
			Name:          p.Name,
			Club:          p.RealTeam.Name,
			Position:      p.Position,
			Price:         p.Price,
			TotalPoints:   p.CalculatedTotalPoints,
			AveragePoints: avg,
		})
	}

	return &res, nil
}
