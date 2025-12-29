package services

import (
	"mcsys/internal/models"
	"mcsys/internal/repositories"
)

type ReceiptService struct {
	repo *repositories.ReceiptRepository
}

func NewReceiptService(repo *repositories.ReceiptRepository) *ReceiptService {
	return &ReceiptService{repo: repo}
}

func (s *ReceiptService) Create(receipt *models.Receipt) error {
	return s.repo.Create(receipt)
}

func (s *ReceiptService) GetAll() ([]models.Receipt, error) {
	return s.repo.GetAll()
}

func (s *ReceiptService) GetByID(id int) (*models.Receipt, error) {
	return s.repo.GetByID(id)
}

func (s *ReceiptService) Update(receipt *models.Receipt) error {
	return s.repo.Update(receipt)
}

func (s *ReceiptService) Delete(id int) error {
	return s.repo.Delete(id)
}

func (s *ReceiptService) GetByReimbursementID(reimID int) ([]models.Receipt, error) {
	return s.repo.GetByReimbursementID(reimID)
}

func (s *ReceiptService) DeleteByReimbursementID(reimID int) error {
	return s.repo.DeleteByReimbursementID(reimID)
}
