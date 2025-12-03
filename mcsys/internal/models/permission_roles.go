package models

type PermissionRole struct {
	RoleID       int `gorm:"primaryKey" json:"role_id"`
	PermissionID int `gorm:"primaryKey" json:"permission_id"`

	Role       Role       `gorm:"foreignKey:RoleID" json:"role"`
	Permission Permission `gorm:"foreignKey:PermissionID" json:"permission"`
}
