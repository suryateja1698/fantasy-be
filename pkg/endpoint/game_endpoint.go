package endpoint

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"github.com/suryateja1698/fantasy-be/pkg/services"
	"github.com/suryateja1698/fantasy-be/pkg/types"
)

type GameEndpoints struct {
	GetGameweeksEndpoint endpoint.Endpoint
	GetFixturesEndpoint  endpoint.Endpoint
	GetPlayersEndpoint   endpoint.Endpoint
	GetClubsEndpoint     endpoint.Endpoint
}

func MakeGameEndpoints(s services.GameService) GameEndpoints {
	return GameEndpoints{
		GetGameweeksEndpoint: makeGetGameweeksEndpoint(s),
		GetFixturesEndpoint:  makeGetFixturesEndpoint(s),
		GetPlayersEndpoint:   makeGetPlayersEndpoint(s),
		GetClubsEndpoint:     makeGetClubsEndpoint(s),
	}
}

func makeGetGameweeksEndpoint(s services.GameService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetGameweeks(ctx)
	}
}

func makeGetFixturesEndpoint(s services.GameService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.GetFixturesRequest)
		return s.GetFixtures(ctx, req.GameweekID)
	}
}

func makeGetPlayersEndpoint(s services.GameService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.GetPlayersRequest)
		return s.GetPlayers(ctx, req.SortBy, req.SortOrder, req.Position, req.Club, req.SearchQuery)
	}
}

func makeGetClubsEndpoint(s services.GameService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetClubs(ctx)
	}
}
