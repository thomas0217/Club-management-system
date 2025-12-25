package services

import (
	"errors"
	"mcsys/internal/config"
	"mcsys/internal/models"
	"mcsys/internal/repositories"

	"gorm.io/gorm"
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

/*
func (s *ReimbursementService) GetAll() ([]models.Reimbursement, error) {
	return s.repo.GetAll()
}
*/

func (s *ReimbursementService) GetPending() ([]models.Reimbursement, error) {
	return s.repo.GetPending()
}

func (s *ReimbursementService) GetAll(includeArchived bool) ([]models.Reimbursement, error) {
	return s.repo.GetAll(includeArchived)
}

func (s *ReimbursementService) GetByID(id int) (*models.Reimbursement, error) {
	return s.repo.GetByID(id)
}

/*
	func (s *ReimbursementService) Update(reimbursement *models.Reimbursement) error {
		if !s.isValidReimbursementType(reimbursement.ReimType) {
			return errors.New("invalid reimbursement type")
		}
		return s.repo.Update(reimbursement)
	}
*/
func (s *ReimbursementService) Update(reimbursement *models.Reimbursement) error {
	// archived 的不能更新
	existing, err := s.repo.GetByID(reimbursement.ID)
	if err != nil {
		return err
	}
	if existing.IsArchived {
		return errors.New("reimbursement is archived and cannot be updated")
	}

	if !s.isValidReimbursementType(reimbursement.ReimType) {
		return errors.New("invalid reimbursement type")
	}
	return s.repo.Update(reimbursement)
}

/*
func (s *ReimbursementService) Delete(id int) error {
	return s.repo.Delete(id)
}*/

func (s *ReimbursementService) Delete(id int) error {
	// 封存後禁止刪除
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if existing.IsArchived {
		return errors.New("reimbursement is archived and cannot be deleted")
	}
	return s.repo.Delete(id)
}

func (s *ReimbursementService) ArchiveByID(id int) error {

	return s.repo.SetArchived(id, true)
}

func (s *ReimbursementService) UnarchiveByID(id int) error {
	return s.repo.SetArchived(id, false)
}

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

func (s *ReimbursementService) GetByAdderID(adderID uint, includeArchived bool) ([]models.Reimbursement, error) {
	return s.repo.GetByAdderID(adderID, includeArchived)
}

func (s *ReimbursementService) IsOwner(id uint, adderID uint) (bool, error) {
	return s.repo.IsOwner(id, adderID)
}

func (s *ReimbursementService) GetAllByAdder(adderID uint, includeArchived bool) ([]models.Reimbursement, error) {
	return s.repo.GetAllByAdder(adderID, includeArchived)
}

func (s *ReimbursementService) GetPendingByAdder(adderID uint) ([]models.Reimbursement, error) {
	return s.repo.GetPendingByAdder(adderID)
}
