package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	httptransport "github.com/go-kit/kit/transport/http"

	"github.com/suryateja1698/fantasy-be/pkg/endpoint"
	"github.com/suryateja1698/fantasy-be/pkg/types"
)

func MakeGameHTTPHandler(r *gin.RouterGroup, endpoints endpoint.GameEndpoints, options []httptransport.ServerOption) {
	gameweeksHandler := httptransport.NewServer(
		endpoints.GetGameweeksEndpoint,
		decodeEmptyRequest,
		encodeGameResponse,
		options...,
	)

	fixturesHandler := httptransport.NewServer(
		endpoints.GetFixturesEndpoint,
		decodeGetFixturesRequest,
		encodeGameResponse,
		options...,
	)

	playersHandler := httptransport.NewServer(
		endpoints.GetPlayersEndpoint,
		decodeGetPlayersRequest,
		encodeGameResponse,
		options...,
	)

	clubsHandler := httptransport.NewServer(
		endpoints.GetClubsEndpoint,
		decodeEmptyRequest,
		encodeGameResponse,
		options...,
	)

	r.GET("/gameweeks", gin.WrapH(gameweeksHandler))
	r.GET("/fixtures", gin.WrapH(fixturesHandler))
	r.GET("/players", gin.WrapH(playersHandler))
	r.GET("/clubs", gin.WrapH(clubsHandler))
}

func decodeEmptyRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return nil, nil
}

func decodeGetFixturesRequest(_ context.Context, r *http.Request) (interface{}, error) {
	gwStr := r.URL.Query().Get("gameweek_id")
	gwID := 0
	if gwStr != "" && gwStr != "All" {
		gwID, _ = strconv.Atoi(gwStr)
	}
	return types.GetFixturesRequest{GameweekID: gwID}, nil
}

func decodeGetPlayersRequest(_ context.Context, r *http.Request) (interface{}, error) {
	sortBy := r.URL.Query().Get("sortBy")
	sortOrder := r.URL.Query().Get("sortOrder")
	position := r.URL.Query().Get("position")
	club := r.URL.Query().Get("club")
	searchQuery := r.URL.Query().Get("search")

	if sortBy == "" {
		sortBy = "total_points"
	}
	if sortOrder == "" {
		sortOrder = "desc"
	}

	return types.GetPlayersRequest{
		SortBy:    sortBy,
		SortOrder:   sortOrder,
		Position:    position,
		Club:        club,
		SearchQuery: searchQuery,
	}, nil
}

func encodeGameResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(response)
}
