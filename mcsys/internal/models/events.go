package models

import "time"

type Event struct {
	ID          int       `gorm:"primaryKey" json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	EventTime   time.Time `json:"event_time"`

	Teams          []Team          `json:"teams"`
	Transactions   []Transaction   `json:"transactions"`
	Reimbursements []Reimbursement `json:"reimbursements"`
}
