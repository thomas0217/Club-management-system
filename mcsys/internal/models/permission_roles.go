package models

type PermissionRole struct {
	RoleID       int `json:"role_id"`
	PermissionID int `json:"permission_id"`

	Role       Role       `json:"role,omitempty"`
	Permission Permission `json:"permission,omitempty"`
}
