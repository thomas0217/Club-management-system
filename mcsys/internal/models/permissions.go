package models

type Permission struct {
	ID          int    `gorm:"primaryKey" json:"id"`
	Target      string `json:"target"` // e.g., "users", "events"
	Action      string `json:"action"` // e.g., "read", "create", "update", "delete"
	Description string `json:"description"`

	PermissionRoles []PermissionRole `json:"permission_roles"`
}
