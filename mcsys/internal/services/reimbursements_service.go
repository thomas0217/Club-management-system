package services

import (
	"mcsys/internal/models"
	"mcsys/internal/repositories"
)

type ReimbursementService struct {
	repo *repositories.ReimbursementRepository
}

func NewReimbursementService(repo *repositories.ReimbursementRepository) *ReimbursementService {
	return &ReimbursementService{repo: repo}
}

func (s *ReimbursementService) Create(reimbursement *models.Reimbursement) error {
	return s.repo.Create(reimbursement)
}

func (s *ReimbursementService) GetAll() ([]models.Reimbursement, error) {
	return s.repo.GetAll()
}

func (s *ReimbursementService) GetByID(id int) (*models.Reimbursement, error) {
	return s.repo.GetByID(id)
}

func (s *ReimbursementService) Update(reimbursement *models.Reimbursement) error {
	return s.repo.Update(reimbursement)
}

func (s *ReimbursementService) Delete(id int) error {
	return s.repo.Delete(id)
}
