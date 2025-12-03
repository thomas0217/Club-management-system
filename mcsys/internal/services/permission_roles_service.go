package services

import (
	"mcsys/internal/models"
	"mcsys/internal/repositories"
)

type PermissionRoleService struct {
	repo *repositories.PermissionRoleRepository
}

func NewPermissionRoleService(repo *repositories.PermissionRoleRepository) *PermissionRoleService {
	return &PermissionRoleService{repo: repo}
}

func (s *PermissionRoleService) Create(permissionRole *models.PermissionRole) error {
	return s.repo.Create(permissionRole)
}

func (s *PermissionRoleService) GetAll() ([]models.PermissionRole, error) {
	return s.repo.GetAll()
}

func (s *PermissionRoleService) GetByID(roleID, permissionID int) (*models.PermissionRole, error) {
	return s.repo.GetByID(roleID, permissionID)
}

func (s *PermissionRoleService) Update(permissionRole *models.PermissionRole) error {
	return s.repo.Update(permissionRole)
}

func (s *PermissionRoleService) Delete(roleID, permissionID int) error {
	return s.repo.Delete(roleID, permissionID)
}
