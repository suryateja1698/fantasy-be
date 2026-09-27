package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	httptransport "github.com/go-kit/kit/transport/http"
	"github.com/suryateja1698/fantasy-be/pkg/endpoint"
	"github.com/suryateja1698/fantasy-be/pkg/types"
)

func MakeAdminHTTPHandler(r *gin.RouterGroup, endpoints endpoint.AdminEndpoints, options []httptransport.ServerOption) {
	r.POST("/players", gin.WrapH(httptransport.NewServer(
		endpoints.CreatePlayerEndpoint,
		decodeCreatePlayerRequest,
		encodeResponse,
		options...,
	)))

	r.PUT("/players/:id", gin.WrapH(httptransport.NewServer(
		endpoints.UpdatePlayerEndpoint,
		decodeUpdatePlayerRequest,
		encodeResponse,
		options...,
	)))

	r.DELETE("/players/:id", gin.WrapH(httptransport.NewServer(
		endpoints.DeletePlayerEndpoint,
		decodeDeletePlayerRequest,
		encodeResponse,
		options...,
	)))

	r.POST("/gameweeks", gin.WrapH(httptransport.NewServer(
		endpoints.CreateGameweekEndpoint,
		decodeCreateGameweekRequest,
		encodeResponse,
		options...,
	)))

	r.PUT("/gameweeks/:id", gin.WrapH(httptransport.NewServer(
		endpoints.UpdateGameweekEndpoint,
		decodeUpdateGameweekRequest,
		encodeResponse,
		options...,
	)))

	r.POST("/fixtures", gin.WrapH(httptransport.NewServer(
		endpoints.CreateFixtureEndpoint,
		decodeCreateFixtureRequest,
		encodeResponse,
		options...,
	)))

	r.PUT("/fixtures/:id", gin.WrapH(httptransport.NewServer(
		endpoints.UpdateFixtureEndpoint,
		decodeUpdateFixtureRequest,
		encodeResponse,
		options...,
	)))

	r.POST("/clubs", gin.WrapH(httptransport.NewServer(
		endpoints.CreateRealTeamEndpoint,
		decodeCreateRealTeamRequest,
		encodeResponse,
		options...,
	)))

	r.GET("/fixtures/:id/stats", gin.WrapH(httptransport.NewServer(
		endpoints.GetFixtureStatsEndpoint,
		decodeGetFixtureStatsRequest,
		encodeResponse,
		options...,
	)))

	r.POST("/fixtures/:id/stats", gin.WrapH(httptransport.NewServer(
		endpoints.SaveFixtureStatsEndpoint,
		decodeSaveFixtureStatsRequest,
		encodeResponse,
		options...,
	)))
}

func decodeCreatePlayerRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req types.CreatePlayerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	return req, nil
}

func decodeUpdatePlayerRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req types.UpdatePlayerRequest
	
	// Since gin.WrapH loses access to Gin's context params easily without some context trick, 
	// we will manually parse the URL to get the ID, but it's better to fetch from query 
	// or body for go-kit wrapped Gin if it doesn't map cleanly.
	// We'll rely on the path parsing here.
	id := "" // For now, we will assume it's in the body or URL. Let's fix this for Gin wrapped HTTP handler.
	// Gin adds the params to context. We can't access it easily here unless we pass it.
	// An alternative for go-kit with gin is to parse from URL path.
	// path is like /api/admin/players/123
	// We can use a simple trick:
	
	id = getIDFromPath(r.URL.Path)

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	req.ID = id
	return req, nil
}

func decodeDeletePlayerRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req types.DeletePlayerRequest
	req.ID = getIDFromPath(r.URL.Path)
	return req, nil
}

func decodeCreateGameweekRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req types.CreateGameweekRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	return req, nil
}

func decodeUpdateGameweekRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req types.UpdateGameweekRequest
	id := getIDFromPath(r.URL.Path)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	req.ID = id
	return req, nil
}

func decodeCreateFixtureRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req types.CreateFixtureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	return req, nil
}

func decodeUpdateFixtureRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req types.UpdateFixtureRequest
	id := getIDFromPath(r.URL.Path)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	req.ID = id
	return req, nil
}

func getIDFromPath(path string) string {
	// Simple path split, assuming /players/:id
	// It's not ideal, but Works for this simple wrap.
	// e.g., /api/admin/players/123
	parts := strings.Split(path, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}

func decodeCreateRealTeamRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req types.CreateRealTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	return req, nil
}

func decodeGetFixtureStatsRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req types.GetFixtureStatsRequest
	parts := strings.Split(r.URL.Path, "/")
	for i, part := range parts {
		if part == "stats" && i > 0 {
			req.FixtureID = parts[i-1]
			break
		}
	}
	return req, nil
}

func decodeSaveFixtureStatsRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req types.SaveFixtureStatsRequest
	parts := strings.Split(r.URL.Path, "/")
	for i, part := range parts {
		if part == "stats" && i > 0 {
			req.FixtureID = parts[i-1]
			break
		}
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	return req, nil
}
