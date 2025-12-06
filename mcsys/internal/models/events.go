package models

import "time"

type Event struct {
	ID          int       `gorm:"primaryKey" json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	EventTime   time.Time `json:"event_time"`

	Teams          []Team          `json:"teams" gorm:"foreignKey:EventID"`
	Transactions   []Transaction   `json:"transactions" gorm:"foreignKey:EventID"`
	Reimbursements []Reimbursement `json:"reimbursements" gorm:"foreignKey:EventID"`
}
