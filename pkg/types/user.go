package types

import (
	"github.com/suryateja1698/fantasy-be/pkg/models"
)

type RegisterUserRequest struct {
	Email           string `json:"email"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	ReenterPassword string `json:"reenter_password"`
	Country         string `json:"country"`
	TeamName        string `json:"team_name"`
}

type RegisterUserResponse struct {
	User *models.User `json:"user,omitempty"`
	Err  string       `json:"err,omitempty"`
}

func (r RegisterUserResponse) error() error {
	if r.Err != "" {
		// Return error type later if needed
		return nil
	}
	return nil
}

type GetUserRequest struct {
	ID uint `json:"id"`
}

type GetUserResponse struct {
	User *models.User `json:"user,omitempty"`
	Err  string       `json:"err,omitempty"`
}

func (r GetUserResponse) error() error {
	if r.Err != "" {
		return nil
	}
	return nil
}
