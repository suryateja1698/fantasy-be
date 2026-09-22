package transport

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	httptransport "github.com/go-kit/kit/transport/http"

	"github.com/suryateja1698/fantasy-be/pkg/endpoint"
)

func MakeGameHTTPHandler(r *gin.RouterGroup, endpoints endpoint.GameEndpoints, options []httptransport.ServerOption) {
	gameweeksHandler := httptransport.NewServer(
		endpoints.GetGameweeksEndpoint,
		decodeEmptyRequest,
		encodeGameResponse,
		options...,
	)

	playersHandler := httptransport.NewServer(
		endpoints.GetPlayersEndpoint,
		decodeEmptyRequest,
		encodeGameResponse,
		options...,
	)

	r.GET("/gameweeks", gin.WrapH(gameweeksHandler))
	r.GET("/players", gin.WrapH(playersHandler))
}

func decodeEmptyRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return nil, nil
}

func encodeGameResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(response)
}
