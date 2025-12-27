package models

import "time"

type Receipt struct {
	ID       int       `json:"id"`
	Path     string    `json:"path"`
	Uploaded time.Time `json:"uploaded"`

	ReimID        int           `json:"reim_id"`
	Reimbursement Reimbursement `json:"reimbursement,omitempty"`
}
