package models

import "time"

type Receipt struct {
	ID       int       `gorm:"primaryKey" json:"id"`
	Path     string    `json:"path"`
	Uploaded time.Time `json:"uploaded"`

	ReimID        int           `json:"reim_id"`
	Reimbursement Reimbursement `json:"reimbursement" gorm:"foreignKey:ReimID"`
}
