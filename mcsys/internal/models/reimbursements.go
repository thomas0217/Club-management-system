package models

import "time"

type Reimbursement struct {
	ID        int       `json:"id"`
	Content   string    `json:"content"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`

	AdderID int  `json:"adder_id"`
	Adder   User `json:"adder,omitempty"`

	ReimType string `json:"reim_type"`
	Purpose  string `json:"purpose"`

	TeamID *int `json:"team_id"`
	Team   Team `json:"team,omitempty"`

	EventID *int  `json:"event_id"`
	Event   Event `json:"event,omitempty"`

	Receipts []Receipt `json:"receipts,omitempty"`

	IsArchived bool       `json:"isArchived"`
	ArchivedAt *time.Time `json:"archivedAt"`
}
