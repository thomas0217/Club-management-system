package repositories

import (
	"mcsys/internal/models"

	"gorm.io/gorm"
)

type PermissionRoleRepository struct {
	db *gorm.DB
}

func NewPermissionRoleRepository(db *gorm.DB) *PermissionRoleRepository {
	return &PermissionRoleRepository{db: db}
}

func (r *PermissionRoleRepository) Create(permissionRole *models.PermissionRole) error {
	return r.db.Create(permissionRole).Error
}

func (r *PermissionRoleRepository) GetAll() ([]models.PermissionRole, error) {
	var permissionRoles []models.PermissionRole
	err := r.db.Find(&permissionRoles).Error
	return permissionRoles, err
}

func (r *PermissionRoleRepository) GetByID(roleID, permissionID int) (*models.PermissionRole, error) {
	var permissionRole models.PermissionRole
	err := r.db.Where("role_id = ? AND permission_id = ?", roleID, permissionID).First(&permissionRole).Error
	return &permissionRole, err
}

func (r *PermissionRoleRepository) Update(permissionRole *models.PermissionRole) error {
	return r.db.Save(permissionRole).Error
}

func (r *PermissionRoleRepository) Delete(roleID, permissionID int) error {
	return r.db.Where("role_id = ? AND permission_id = ?", roleID, permissionID).Delete(&models.PermissionRole{}).Error
}
