package services

import (
	"mcsys/internal/models"
	"mcsys/internal/repositories"
)

type PermissionService struct {
	repo *repositories.PermissionRepository
}

func NewPermissionService(repo *repositories.PermissionRepository) *PermissionService {
	return &PermissionService{repo: repo}
}

func (s *PermissionService) Create(permission *models.Permission) error {
	return s.repo.Create(permission)
}

func (s *PermissionService) GetAll() ([]models.Permission, error) {
	return s.repo.GetAll()
}

func (s *PermissionService) GetByID(id int) (*models.Permission, error) {
	return s.repo.GetByID(id)
}

func (s *PermissionService) Update(permission *models.Permission) error {
	return s.repo.Update(permission)
}

func (s *PermissionService) Delete(id int) error {
	return s.repo.Delete(id)
}
