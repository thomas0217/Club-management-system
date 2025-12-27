package models

type Team struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Budget float64 `json:"budget"`

	EventID int   `json:"event_id"`
	Event   Event `json:"event,omitempty"`

	TeamUsers []TeamUser `json:"team_users,omitempty"`
}
