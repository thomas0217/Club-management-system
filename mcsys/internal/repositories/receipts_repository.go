package repositories

import (
	"mcsys/internal/models"

	"gorm.io/gorm"
)

type ReceiptRepository struct {
	db *gorm.DB
}

func NewReceiptRepository(db *gorm.DB) *ReceiptRepository {
	return &ReceiptRepository{db: db}
}

func (r *ReceiptRepository) Create(receipt *models.Receipt) error {
	return r.db.Create(receipt).Error
}

func (r *ReceiptRepository) GetAll() ([]models.Receipt, error) {
	var receipts []models.Receipt
	err := r.db.Find(&receipts).Error
	return receipts, err
}

func (r *ReceiptRepository) GetByID(id int) (*models.Receipt, error) {
	var receipt models.Receipt
	err := r.db.First(&receipt, id).Error
	return &receipt, err
}

func (r *ReceiptRepository) Update(receipt *models.Receipt) error {
	return r.db.Save(receipt).Error
}

func (r *ReceiptRepository) Delete(id int) error {
	return r.db.Delete(&models.Receipt{}, id).Error
}

func (r *ReceiptRepository) GetByReimbursementID(reimID int) ([]models.Receipt, error) {
	var receipts []models.Receipt
	err := r.db.Where("reim_id = ?", reimID).Find(&receipts).Error
	return receipts, err
}

func (r *ReceiptRepository) DeleteByReimbursementID(reimID int) error {
	return r.db.Where("reim_id = ?", reimID).Delete(&models.Receipt{}).Error
}
