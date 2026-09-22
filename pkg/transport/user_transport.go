package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-kit/kit/transport"
	httptransport "github.com/go-kit/kit/transport/http"
	kitlog "github.com/go-kit/log"
	
	"github.com/suryateja1698/fantasy-be/pkg/endpoint"
	"github.com/suryateja1698/fantasy-be/pkg/types"
)

// MakeHTTPHandler mounts all of the service endpoints into an http.Handler.
func MakeHTTPHandler(endpoints endpoint.UserEndpoints, logger kitlog.Logger) http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	options := []httptransport.ServerOption{
		httptransport.ServerErrorHandler(transport.NewLogErrorHandler(logger)),
		httptransport.ServerErrorEncoder(encodeError),
	}

	registerHandler := httptransport.NewServer(
		endpoints.RegisterUserEndpoint,
		decodeRegisterUserRequest,
		encodeResponse,
		options...,
	)

	getUserHandler := httptransport.NewServer(
		endpoints.GetUserEndpoint,
		decodeGetUserRequest,
		encodeResponse,
		options...,
	)

	loginHandler := httptransport.NewServer(
		endpoints.LoginUserEndpoint,
		decodeLoginUserRequest,
		encodeResponse,
		options...,
	)

	refreshHandler := httptransport.NewServer(
		endpoints.RefreshUserEndpoint,
		decodeRefreshUserRequest,
		encodeResponse,
		options...,
	)

	logoutHandler := httptransport.NewServer(
		endpoints.LogoutUserEndpoint,
		decodeLogoutUserRequest,
		encodeResponse,
		options...,
	)

	r.POST("/users/register", gin.WrapH(registerHandler))
	r.POST("/users/login", gin.WrapH(loginHandler))
	r.POST("/users/refresh", gin.WrapH(refreshHandler))
	r.POST("/users/logout", gin.WrapH(logoutHandler))

	r.GET("/users/:id", func(c *gin.Context) {
		type key string
		ctx := context.WithValue(c.Request.Context(), key("id"), c.Param("id"))
		c.Request = c.Request.WithContext(ctx)
		getUserHandler.ServeHTTP(c.Writer, c.Request)
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return r
}

func decodeRegisterUserRequest(_ context.Context, r *http.Request) (request interface{}, err error) {
	var req types.RegisterUserRequest
	if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
		return nil, e
	}
	return req, nil
}

func decodeLoginUserRequest(_ context.Context, r *http.Request) (request interface{}, err error) {
	var req types.LoginUserRequest
	if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
		return nil, e
	}
	return req, nil
}

func decodeRefreshUserRequest(_ context.Context, r *http.Request) (request interface{}, err error) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		return types.RefreshUserRequest{}, nil // Let the service handle empty token or return err
	}
	return types.RefreshUserRequest{RefreshToken: cookie.Value}, nil
}

func decodeLogoutUserRequest(_ context.Context, r *http.Request) (request interface{}, err error) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		return types.LogoutUserRequest{}, nil
	}
	return types.LogoutUserRequest{RefreshToken: cookie.Value}, nil
}

func decodeGetUserRequest(_ context.Context, r *http.Request) (request interface{}, err error) {
	type key string
	idStr, _ := r.Context().Value(key("id")).(string)
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, err
	}
	return types.GetUserRequest{ID: uint(id)}, nil
}

func encodeResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	if e, ok := response.(errorer); ok && e.Failed() != nil {
		encodeError(ctx, e.Failed(), w)
		return nil
	}
	if loginResp, ok := response.(types.LoginUserResponse); ok && loginResp.Err == "" {
		http.SetCookie(w, &http.Cookie{
			Name:     "access_token",
			Value:    loginResp.AccessToken,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   6 * 3600,
		})
		http.SetCookie(w, &http.Cookie{
			Name:     "refresh_token",
			Value:    loginResp.RefreshToken,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   24 * 3600,
		})
	}
	if logoutResp, ok := response.(types.LogoutUserResponse); ok && logoutResp.Err == "" {
		http.SetCookie(w, &http.Cookie{
			Name:     "access_token",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			MaxAge:   -1,
		})
		http.SetCookie(w, &http.Cookie{
			Name:     "refresh_token",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			MaxAge:   -1,
		})
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(response)
}

type errorer interface {
	Failed() error
}

func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": err.Error(),
	})
}
