package types

import "github.com/suryateja1698/fantasy-be/pkg/models"

type CreatePlayerRequest struct {
	Player models.Player `json:"player"`
}

type CreatePlayerResponse struct {
	Player *models.Player `json:"player,omitempty"`
	Err    string         `json:"err,omitempty"`
}

func (r CreatePlayerResponse) Failed() error {
	if r.Err != "" {
		return &AppError{Message: r.Err}
	}
	return nil
}

type UpdatePlayerRequest struct {
	ID     string        `json:"-"`
	Player models.Player `json:"player"`
}

type UpdatePlayerResponse struct {
	Player *models.Player `json:"player,omitempty"`
	Err    string         `json:"err,omitempty"`
}

func (r UpdatePlayerResponse) Failed() error {
	if r.Err != "" {
		return &AppError{Message: r.Err}
	}
	return nil
}

type DeletePlayerRequest struct {
	ID string `json:"-"`
}

type DeletePlayerResponse struct {
	Err string `json:"err,omitempty"`
}

func (r DeletePlayerResponse) Failed() error {
	if r.Err != "" {
		return &AppError{Message: r.Err}
	}
	return nil
}

type CreateGameweekRequest struct {
	Gameweek models.Gameweek `json:"gameweek"`
}

type CreateGameweekResponse struct {
	Gameweek *models.Gameweek `json:"gameweek,omitempty"`
	Err      string           `json:"err,omitempty"`
}

func (r CreateGameweekResponse) Failed() error {
	if r.Err != "" {
		return &AppError{Message: r.Err}
	}
	return nil
}

type UpdateGameweekRequest struct {
	ID       string          `json:"-"`
	Gameweek models.Gameweek `json:"gameweek"`
}

type UpdateGameweekResponse struct {
	Gameweek *models.Gameweek `json:"gameweek,omitempty"`
	Err      string           `json:"err,omitempty"`
}

func (r UpdateGameweekResponse) Failed() error {
	if r.Err != "" {
		return &AppError{Message: r.Err}
	}
	return nil
}

type CreateFixtureRequest struct {
	Fixture models.Fixture `json:"fixture"`
}

type CreateFixtureResponse struct {
	Fixture *models.Fixture `json:"fixture,omitempty"`
	Err     string          `json:"err,omitempty"`
}

func (r CreateFixtureResponse) Failed() error {
	if r.Err != "" {
		return &AppError{Message: r.Err}
	}
	return nil
}

type UpdateFixtureRequest struct {
	ID      string         `json:"-"`
	Fixture models.Fixture `json:"fixture"`
}

type UpdateFixtureResponse struct {
	Fixture *models.Fixture `json:"fixture,omitempty"`
	Err     string          `json:"err,omitempty"`
}

func (r UpdateFixtureResponse) Failed() error {
	if r.Err != "" {
		return &AppError{Message: r.Err}
	}
	return nil
}

type AppError struct {
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

type CreateRealTeamRequest struct {
	RealTeam models.RealTeam `json:"real_team"`
}

type CreateRealTeamResponse struct {
	RealTeam *models.RealTeam `json:"real_team,omitempty"`
	Err      string           `json:"err,omitempty"`
}

func (r CreateRealTeamResponse) Failed() error {
	if r.Err != "" {
		return &AppError{Message: r.Err}
	}
	return nil
}

type GetFixtureStatsRequest struct {
	FixtureID string `json:"-"`
}

type GetFixtureStatsResponse struct {
	Stats []models.PlayerGameweekStat `json:"stats"`
	Err   string                      `json:"err,omitempty"`
}

func (r GetFixtureStatsResponse) Failed() error {
	if r.Err != "" {
		return &AppError{Message: r.Err}
	}
	return nil
}

type SaveFixtureStatsRequest struct {
	FixtureID string                      `json:"-"`
	Stats     []models.PlayerGameweekStat `json:"stats"`
}

type SaveFixtureStatsResponse struct {
	Err string `json:"err,omitempty"`
}

func (r SaveFixtureStatsResponse) Failed() error {
	if r.Err != "" {
		return &AppError{Message: r.Err}
	}
	return nil
}
