package repositories

import (
	"mcsys/internal/models"

	"gorm.io/gorm"
)

type ReimbursementRepository struct {
	db *gorm.DB
}

func NewReimbursementRepository(db *gorm.DB) *ReimbursementRepository {
	return &ReimbursementRepository{db: db}
}

func (r *ReimbursementRepository) Create(reimbursement *models.Reimbursement) error {
	return r.db.Create(reimbursement).Error
}

func (r *ReimbursementRepository) GetAll() ([]models.Reimbursement, error) {
	var reimbursements []models.Reimbursement
	err := r.db.Preload("Adder").Preload("Team").Preload("Event").Find(&reimbursements).Error
	return reimbursements, err
}

func (r *ReimbursementRepository) GetPending() ([]models.Reimbursement, error) {
	var reimbursements []models.Reimbursement
	err := r.db.Preload("Adder").Preload("Team").Preload("Event").Where("status = ?", "Pending").Find(&reimbursements).Error
	return reimbursements, err
}

func (r *ReimbursementRepository) GetByID(id int) (*models.Reimbursement, error) {
	var reimbursement models.Reimbursement
	err := r.db.Preload("Adder").Preload("Team").Preload("Event").Preload("Receipts").First(&reimbursement, id).Error
	return &reimbursement, err
}

func (r *ReimbursementRepository) Update(reimbursement *models.Reimbursement) error {
	return r.db.Save(reimbursement).Error
}

func (r *ReimbursementRepository) Delete(id int) error {
	return r.db.Delete(&models.Reimbursement{}, id).Error
}
