package models

type Team struct {
	ID     int     `gorm:"primaryKey" json:"id"`
	Name   string  `json:"name"`
	Budget float64 `json:"budget"`

	EventID int   `json:"event_id"`
	Event   Event `gorm:"foreignKey:EventID" json:"event"`

	TeamUsers []TeamUser `json:"team_users"`
}
