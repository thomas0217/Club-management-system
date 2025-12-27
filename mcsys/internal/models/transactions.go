package models

import "time"

type Transaction struct {
	ID        int       `json:"id"`
	TransName string    `json:"name"`
	TransType string    `json:"trans_type"`
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`

	OperatorID int  `json:"operator_id"`
	Operator   User `json:"operator,omitempty"`

	EventID *int  `json:"event_id"`
	Event   Event `json:"event,omitempty"`
}
