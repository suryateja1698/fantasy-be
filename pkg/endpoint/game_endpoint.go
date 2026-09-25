package endpoint

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"github.com/suryateja1698/fantasy-be/pkg/services"
	"github.com/suryateja1698/fantasy-be/pkg/types"
)

type GameEndpoints struct {
	GetGameweeksEndpoint endpoint.Endpoint
	GetPlayersEndpoint   endpoint.Endpoint
	GetClubsEndpoint     endpoint.Endpoint
}

func MakeGameEndpoints(s services.GameService) GameEndpoints {
	return GameEndpoints{
		GetGameweeksEndpoint: makeGetGameweeksEndpoint(s),
		GetPlayersEndpoint:   makeGetPlayersEndpoint(s),
		GetClubsEndpoint:     makeGetClubsEndpoint(s),
	}
}

func makeGetGameweeksEndpoint(s services.GameService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetGameweeks(ctx)
	}
}

func makeGetPlayersEndpoint(s services.GameService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.GetPlayersRequest)
		return s.GetPlayers(ctx, req.SortBy, req.SortOrder, req.Position, req.Club)
	}
}

func makeGetClubsEndpoint(s services.GameService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetClubs(ctx)
	}
}
