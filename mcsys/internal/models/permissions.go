package models

type Permission struct {
	ID          int    `json:"id"`
	Target      string `json:"target"`
	Action      string `json:"action"`
	Description string `json:"description"`

	PermissionRoles []PermissionRole `json:"permission_roles,omitempty"`
}
