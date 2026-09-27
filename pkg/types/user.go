package types

import (
	"errors"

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

func (r RegisterUserResponse) Failed() error {
	if r.Err != "" {
		return errors.New(r.Err)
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

func (r GetUserResponse) Failed() error {
	if r.Err != "" {
		return errors.New(r.Err)
	}
	return nil
}

type LoginUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginUserResponse struct {
	AccessToken  string `json:"-"` // Not returning in JSON, used for cookies
	RefreshToken string `json:"-"` // Not returning in JSON, used for cookies
	Err          string `json:"err,omitempty"`
}

func (r LoginUserResponse) Failed() error {
	if r.Err != "" {
		return errors.New(r.Err)
	}
	return nil
}

type RefreshUserRequest struct {
	RefreshToken string `json:"-"` // From cookie
}

type LogoutUserRequest struct {
	RefreshToken string `json:"-"` // From cookie
}

type LogoutUserResponse struct {
	Success bool   `json:"success"`
	Err     string `json:"err,omitempty"`
}

func (r LogoutUserResponse) Failed() error {
	if r.Err != "" {
		return errors.New(r.Err)
	}
	return nil
}
