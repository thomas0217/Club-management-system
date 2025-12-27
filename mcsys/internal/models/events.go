package models

import "time"

type Event struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	EventTime   time.Time `json:"event_time"`

	Teams          []Team          `json:"teams,omitempty"`
	Transactions   []Transaction   `json:"transactions,omitempty"`
	Reimbursements []Reimbursement `json:"reimbursements,omitempty"`
}
