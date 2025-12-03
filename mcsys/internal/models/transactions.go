package models

import "time"

type Transaction struct {
	ID        int       `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	TransName string    `json:"trans_name"`
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`

	OperatorID int  `json:"operator_id"`
	Operator   User `json:"operator" gorm:"foreignKey:OperatorID"`

	EventID int   `json:"event_id"`
	Event   Event `json:"event" gorm:"foreignKey:EventID"`
}
