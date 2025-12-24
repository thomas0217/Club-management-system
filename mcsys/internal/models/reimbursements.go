package models

import "time"

type Reimbursement struct {
	ID        int       `gorm:"primaryKey" json:"id"`
	Content   string    `json:"content"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`

	AdderID int  `json:"adder_id"`
	Adder   User `json:"adder" gorm:"foreignKey:AdderID"`

	ReimType string `json:"reim_type"`
	Purpose  string `json:"purpose"`

	TeamID *int `json:"team_id"`
	Team   Team `gorm:"foreignKey:TeamID" json:"team"`

	EventID *int  `json:"event_id"`
	Event   Event `gorm:"foreignKey:EventID" json:"event"`

	Receipts []Receipt `json:"receipts" gorm:"foreignKey:ReimID"`

	IsArchived bool       `json:"isArchived" gorm:"column:is_archived;default:false"`
	ArchivedAt *time.Time `json:"archivedAt" gorm:"column:archived_at"`
}
