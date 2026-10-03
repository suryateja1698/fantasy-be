package types

import "time"

type RealTeamResponse struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"short_name"`
	LogoURL   string `json:"logo_url"`
}

type FixtureResponse struct {
	ID          uint             `json:"id"`
	GameweekID  uint             `json:"gameweek_id"`
	HomeTeam    RealTeamResponse `json:"home_team"`
	AwayTeam    RealTeamResponse `json:"away_team"`
	KickoffTime time.Time        `json:"kickoff_time"`
	HomeScore   int              `json:"home_score"`
	AwayScore   int              `json:"away_score"`
	IsFinished  bool             `json:"is_finished"`
}

type GameweekResponse struct {
	ID           uint      `json:"id"`
	Name         string    `json:"name"`
	DeadlineTime time.Time `json:"deadline_time"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
	IsFinished   bool      `json:"is_finished"`
}

type GetGameweeksResponse struct {
	Gameweeks []GameweekResponse `json:"gameweeks"`
}

type GetFixturesRequest struct {
	GameweekID int `json:"gameweek_id"`
}

type GetFixturesResponse struct {
	Fixtures []FixtureResponse `json:"fixtures"`
}

type PlayerResponse struct {
	ID            uint    `json:"id"`
	Name          string  `json:"name"`
	Club          string  `json:"club"`
	Position      string  `json:"position"`
	Price         float64 `json:"price"`
	TotalPoints   int     `json:"total_points"`
	AveragePoints float64 `json:"average_points"`
}

type GetPlayersRequest struct {
	SortBy    string `json:"sort_by"`
	SortOrder string `json:"sort_order"`
	Position    string `json:"position"`
	Club        string `json:"club"`
	SearchQuery string `json:"search_query"`
}

type GetPlayersResponse struct {
	Players []PlayerResponse `json:"players"`
}

type GetClubsResponse struct {
	Clubs []RealTeamResponse `json:"clubs"`
}
