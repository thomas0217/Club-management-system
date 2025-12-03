package models

type User struct {
	ID          int    `gorm:"primaryKey" json:"id"`
	Name        string `json:"name"`
	School      string `json:"school"`
	LeaderTitle string `json:"leader_title"`
	Account     string `json:"account"`
	Password    string `json:"password"`
	BankAccount string `json:"bank_account"`

	RoleID int  `json:"role_id"`
	Role   Role `gorm:"foreignKey:RoleID" json:"role"`
}
