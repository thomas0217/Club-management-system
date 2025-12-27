package models

type TeamUser struct {
	TeamID int `json:"team_id"`
	UserID int `json:"user_id"`

	Team Team `json:"team,omitempty"`
	User User `json:"user,omitempty"`
}
