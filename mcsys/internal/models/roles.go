package models

type Role struct {
	ID   int    `json:"id"`
	Name string `json:"name"`

	PermissionRoles []PermissionRole `json:"permission_roles,omitempty"`
	Users           []User           `json:"users,omitempty"`
}
