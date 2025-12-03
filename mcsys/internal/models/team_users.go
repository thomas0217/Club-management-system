package models

type TeamUser struct {
	TeamID int `gorm:"primaryKey" json:"team_id"`
	UserID int `gorm:"primaryKey" json:"user_id"`

	Team Team `json:"team" gorm:"foreignKey:TeamID"`
	User User `json:"user" gorm:"foreignKey:UserID"`
}
