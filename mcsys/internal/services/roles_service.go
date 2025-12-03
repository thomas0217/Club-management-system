package services

import (
	"mcsys/internal/models"
	"mcsys/internal/repositories"
)

type RoleService struct {
	repo *repositories.RoleRepository
}

func NewRoleService(repo *repositories.RoleRepository) *RoleService {
	return &RoleService{repo: repo}
}

func (s *RoleService) Create(role *models.Role) error {
	return s.repo.Create(role)
}

func (s *RoleService) GetAll() ([]models.Role, error) {
	return s.repo.GetAll()
}

func (s *RoleService) GetByID(id int) (*models.Role, error) {
	return s.repo.GetByID(id)
}

func (s *RoleService) Update(role *models.Role) error {
	return s.repo.Update(role)
}

func (s *RoleService) Delete(id int) error {
	return s.repo.Delete(id)
}
