package endpoint

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/suryateja1698/fantasy-be/pkg/services"
	"github.com/suryateja1698/fantasy-be/pkg/types"
)

// UserEndpoints holds all Go kit endpoints for the User service.
type UserEndpoints struct {
	RegisterUserEndpoint endpoint.Endpoint
	GetUserEndpoint      endpoint.Endpoint
}

// MakeUserEndpoints initializes all Go kit endpoints for the User service.
func MakeUserEndpoints(s services.UserService) UserEndpoints {
	return UserEndpoints{
		RegisterUserEndpoint: makeRegisterUserEndpoint(s),
		GetUserEndpoint:      makeGetUserEndpoint(s),
	}
}

func makeRegisterUserEndpoint(s services.UserService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.RegisterUserRequest)
		u, err := s.RegisterUser(ctx, req.Email, req.Username, req.Password, req.ReenterPassword, req.Country, req.TeamName)
		if err != nil {
			return types.RegisterUserResponse{Err: err.Error()}, nil
		}
		return types.RegisterUserResponse{User: u}, nil
	}
}

func makeGetUserEndpoint(s services.UserService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(types.GetUserRequest)
		u, err := s.GetUser(ctx, req.ID)
		if err != nil {
			return types.GetUserResponse{Err: err.Error()}, nil
		}
		return types.GetUserResponse{User: u}, nil
	}
}
