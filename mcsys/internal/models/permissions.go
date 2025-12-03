package models

type Permission struct {
	ID          int    `gorm:"primaryKey" json:"id"`
	Target      string `json:"target"`
	Level       int    `json:"level"`
	Description string `json:"description"`

	PermissionRoles []PermissionRole `json:"permission_roles"`
}
