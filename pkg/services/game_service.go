package services

import (
	"context"
	"sort"

	"github.com/go-kit/log"

	"github.com/suryateja1698/fantasy-be/pkg/repositories"
	"github.com/suryateja1698/fantasy-be/pkg/types"
)

type GameService interface {
	GetGameweeks(ctx context.Context) (*types.GetGameweeksResponse, error)
	GetFixtures(ctx context.Context, gameweekID int) (*types.GetFixturesResponse, error)
	GetPlayers(ctx context.Context, sortBy string, sortOrder string, position string, club string, searchQuery string) (*types.GetPlayersResponse, error)
	GetClubs(ctx context.Context) (*types.GetClubsResponse, error)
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
	gameweeks, err := s.repo.GetGameweeks(ctx)
	if err != nil {
		return nil, err
	}

	var res types.GetGameweeksResponse
	for _, gw := range gameweeks {
		res.Gameweeks = append(res.Gameweeks, types.GameweekResponse{
			ID:           gw.ID,
			Name:         gw.Name,
			DeadlineTime: gw.DeadlineTime,
			StartTime:    gw.StartTime,
			EndTime:      gw.EndTime,
			IsFinished:   gw.IsFinished,
		})
	}

	return &res, nil
}

func (s *gameService) GetFixtures(ctx context.Context, gameweekID int) (*types.GetFixturesResponse, error) {
	fixtures, err := s.repo.GetFixtures(ctx, gameweekID)
	if err != nil {
		return nil, err
	}

	var res types.GetFixturesResponse
	for _, f := range fixtures {
		res.Fixtures = append(res.Fixtures, types.FixtureResponse{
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
	return &res, nil
}

func (s *gameService) GetPlayers(ctx context.Context, sortBy string, sortOrder string, position string, club string, searchQuery string) (*types.GetPlayersResponse, error) {
	players, err := s.repo.GetPlayersWithStats(ctx, position, club, searchQuery)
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

	sort.Slice(res.Players, func(i, j int) bool {
		p1, p2 := res.Players[i], res.Players[j]

		isLess := false
		isEqual := false

		switch sortBy {
		case "name":
			isLess = p1.Name < p2.Name
			isEqual = p1.Name == p2.Name
		case "club":
			isLess = p1.Club < p2.Club
			isEqual = p1.Club == p2.Club
		case "total_points":
			isLess = p1.TotalPoints < p2.TotalPoints
			isEqual = p1.TotalPoints == p2.TotalPoints
		case "avg_points":
			isLess = p1.AveragePoints < p2.AveragePoints
			isEqual = p1.AveragePoints == p2.AveragePoints
		case "price":
			isLess = p1.Price < p2.Price
			isEqual = p1.Price == p2.Price
		default:
			// Default to total_points
			isLess = p1.TotalPoints < p2.TotalPoints
			isEqual = p1.TotalPoints == p2.TotalPoints
		}

		if !isEqual {
			if sortOrder == "desc" {
				return !isLess
			}
			return isLess
		}

		// Tie-breakers: total_points (desc), average_points (desc), price (desc)
		if p1.TotalPoints != p2.TotalPoints {
			return p1.TotalPoints > p2.TotalPoints
		}
		if p1.AveragePoints != p2.AveragePoints {
			return p1.AveragePoints > p2.AveragePoints
		}
		if p1.Price != p2.Price {
			return p1.Price > p2.Price
		}
		return p1.Name < p2.Name
	})

	return &res, nil
}

func (s *gameService) GetClubs(ctx context.Context) (*types.GetClubsResponse, error) {
	clubs, err := s.repo.GetClubs(ctx)
	if err != nil {
		return nil, err
	}
	var res types.GetClubsResponse
	for _, c := range clubs {
		res.Clubs = append(res.Clubs, types.RealTeamResponse{
			ID:        c.ID,
			Name:      c.Name,
			ShortName: c.ShortName,
			LogoURL:   c.LogoURL,
		})
	}
	return &res, nil
}
