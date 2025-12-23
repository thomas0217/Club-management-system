package repositories

import (
	"mcsys/internal/models"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(transaction *models.Transaction) error {
	return r.db.Create(transaction).Error
}

func (r *TransactionRepository) GetAll() ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.Preload("Event").Preload("Operator").Find(&transactions).Error
	return transactions, err
}

func (r *TransactionRepository) GetByID(id int) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.Preload("Event").Preload("Operator").First(&transaction, id).Error
	return &transaction, err
}

func (r *TransactionRepository) Update(transaction *models.Transaction) error {
	return r.db.Save(transaction).Error
}

func (r *TransactionRepository) Delete(id int) error {
	return r.db.Delete(&models.Transaction{}, id).Error
}
