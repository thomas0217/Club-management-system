package services

import (
	"errors"
	"mcsys/internal/config"
	"mcsys/internal/models"
	"mcsys/internal/repositories"
)

type ReimbursementService struct {
	repo *repositories.ReimbursementRepository
	cfg  *config.Config
}

func NewReimbursementService(repo *repositories.ReimbursementRepository, cfg *config.Config) *ReimbursementService {
	return &ReimbursementService{repo: repo, cfg: cfg}
}

func (s *ReimbursementService) isValidReimbursementType(t string) bool {
	if t == "" {
		return false
	}
	for _, v := range s.cfg.ReimTypes {
		if t == v {
			return true
		}
	}
	return false
}

func (s *ReimbursementService) Create(reimbursement *models.Reimbursement) error {
	if !s.isValidReimbursementType(reimbursement.ReimType) {
		return errors.New("invalid reimbursement type")
	}
	return s.repo.Create(reimbursement)
}

func (s *ReimbursementService) GetAll() ([]models.Reimbursement, error) {
	return s.repo.GetAll()
}

func (s *ReimbursementService) GetPending() ([]models.Reimbursement, error) {
	return s.repo.GetPending()
}

func (s *ReimbursementService) GetByID(id int) (*models.Reimbursement, error) {
	return s.repo.GetByID(id)
}

func (s *ReimbursementService) Update(reimbursement *models.Reimbursement) error {
	if !s.isValidReimbursementType(reimbursement.ReimType) {
		return errors.New("invalid reimbursement type")
	}
	return s.repo.Update(reimbursement)
}

func (s *ReimbursementService) Delete(id int) error {
	return s.repo.Delete(id)
}
