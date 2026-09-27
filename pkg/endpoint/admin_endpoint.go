package endpoint

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/suryateja1698/fantasy-be/pkg/services"
	"github.com/suryateja1698/fantasy-be/pkg/types"
)

type AdminEndpoints struct {
	CreatePlayerEndpoint     endpoint.Endpoint
	UpdatePlayerEndpoint     endpoint.Endpoint
	DeletePlayerEndpoint     endpoint.Endpoint
	CreateGameweekEndpoint   endpoint.Endpoint
	UpdateGameweekEndpoint   endpoint.Endpoint
	CreateFixtureEndpoint    endpoint.Endpoint
	UpdateFixtureEndpoint    endpoint.Endpoint
	CreateRealTeamEndpoint   endpoint.Endpoint
	GetFixtureStatsEndpoint  endpoint.Endpoint
	SaveFixtureStatsEndpoint endpoint.Endpoint
}

func MakeAdminEndpoints(s services.AdminService) AdminEndpoints {
	return AdminEndpoints{
		CreatePlayerEndpoint:     makeCreatePlayerEndpoint(s),
		UpdatePlayerEndpoint:     makeUpdatePlayerEndpoint(s),
		DeletePlayerEndpoint:     makeDeletePlayerEndpoint(s),
		CreateGameweekEndpoint:   makeCreateGameweekEndpoint(s),
		UpdateGameweekEndpoint:   makeUpdateGameweekEndpoint(s),
		CreateFixtureEndpoint:    makeCreateFixtureEndpoint(s),
		UpdateFixtureEndpoint:    makeUpdateFixtureEndpoint(s),
		CreateRealTeamEndpoint:   makeCreateRealTeamEndpoint(s),
		GetFixtureStatsEndpoint:  makeGetFixtureStatsEndpoint(s),
		SaveFixtureStatsEndpoint: makeSaveFixtureStatsEndpoint(s),
	}
}

func makeCreatePlayerEndpoint(s services.AdminService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.CreatePlayerRequest)
		player, err := s.CreatePlayer(ctx, &req.Player)
		if err != nil {
			return types.CreatePlayerResponse{Err: err.Error()}, nil
		}
		return types.CreatePlayerResponse{Player: player}, nil
	}
}

func makeUpdatePlayerEndpoint(s services.AdminService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.UpdatePlayerRequest)
		player, err := s.UpdatePlayer(ctx, req.ID, &req.Player)
		if err != nil {
			return types.UpdatePlayerResponse{Err: err.Error()}, nil
		}
		return types.UpdatePlayerResponse{Player: player}, nil
	}
}

func makeDeletePlayerEndpoint(s services.AdminService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.DeletePlayerRequest)
		err := s.DeletePlayer(ctx, req.ID)
		if err != nil {
			return types.DeletePlayerResponse{Err: err.Error()}, nil
		}
		return types.DeletePlayerResponse{}, nil
	}
}

func makeCreateGameweekEndpoint(s services.AdminService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.CreateGameweekRequest)
		gw, err := s.CreateGameweek(ctx, &req.Gameweek)
		if err != nil {
			return types.CreateGameweekResponse{Err: err.Error()}, nil
		}
		return types.CreateGameweekResponse{Gameweek: gw}, nil
	}
}

func makeUpdateGameweekEndpoint(s services.AdminService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.UpdateGameweekRequest)
		gw, err := s.UpdateGameweek(ctx, req.ID, &req.Gameweek)
		if err != nil {
			return types.UpdateGameweekResponse{Err: err.Error()}, nil
		}
		return types.UpdateGameweekResponse{Gameweek: gw}, nil
	}
}

func makeCreateFixtureEndpoint(s services.AdminService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.CreateFixtureRequest)
		fixture, err := s.CreateFixture(ctx, &req.Fixture)
		if err != nil {
			return types.CreateFixtureResponse{Err: err.Error()}, nil
		}
		return types.CreateFixtureResponse{Fixture: fixture}, nil
	}
}

func makeUpdateFixtureEndpoint(s services.AdminService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.UpdateFixtureRequest)
		fixture, err := s.UpdateFixture(ctx, req.ID, &req.Fixture)
		if err != nil {
			return types.UpdateFixtureResponse{Err: err.Error()}, nil
		}
		return types.UpdateFixtureResponse{Fixture: fixture}, nil
	}
}

func makeCreateRealTeamEndpoint(s services.AdminService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.CreateRealTeamRequest)
		team, err := s.CreateRealTeam(ctx, &req.RealTeam)
		if err != nil {
			return types.CreateRealTeamResponse{Err: err.Error()}, nil
		}
		return types.CreateRealTeamResponse{RealTeam: team}, nil
	}
}

func makeGetFixtureStatsEndpoint(s services.AdminService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.GetFixtureStatsRequest)
		stats, err := s.GetFixtureStats(ctx, req.FixtureID)
		if err != nil {
			return types.GetFixtureStatsResponse{Err: err.Error()}, nil
		}
		return types.GetFixtureStatsResponse{Stats: stats}, nil
	}
}

func makeSaveFixtureStatsEndpoint(s services.AdminService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.SaveFixtureStatsRequest)
		err := s.SaveFixtureStats(ctx, req.Stats)
		if err != nil {
			return types.SaveFixtureStatsResponse{Err: err.Error()}, nil
		}
		return types.SaveFixtureStatsResponse{}, nil
	}
}
