package models

type Role struct {
	ID   int    `gorm:"primaryKey" json:"id"`
	Name string `gorm:"unique" json:"name"`

	PermissionRoles []PermissionRole `json:"permission_roles,omitempty"`
	Users           []User           `json:"users,omitempty"`
}
