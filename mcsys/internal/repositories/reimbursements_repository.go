package repositories

import (
	"log"
	"mcsys/internal/models"
	"time"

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

/*
	 OLD VERSION
		func (r *ReimbursementRepository) GetAll() ([]models.Reimbursement, error) {
			var reimbursements []models.Reimbursement
			err := r.db.Preload("Adder").Preload("Team").Preload("Event").Find(&reimbursements).Error
			return reimbursements, err
		}
*/
func (r *ReimbursementRepository) GetAll(includeArchived bool) ([]models.Reimbursement, error) {
	var reimbursements []models.Reimbursement

	q := r.db.Preload("Adder").Preload("Team").Preload("Event").Model(&models.Reimbursement{})
	if !includeArchived {
		q = q.Where("is_archived = ?", false)
	}

	err := q.Find(&reimbursements).Error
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

func (r *ReimbursementRepository) SetArchived(id int, archived bool) error {
	updates := map[string]any{
		"is_archived": archived,
	}

	if archived {
		updates["archived_at"] = time.Now()
	} else {
		updates["archived_at"] = nil
	}

	return r.db.Model(&models.Reimbursement{}).Where("id = ?", id).Updates(updates).Error
}

// CountBlockingRecords counts Approved/Paid records for a user in a specific team
func (r *ReimbursementRepository) CountBlockingRecords(teamID, userID int) (int64, error) {
	var count int64
	err := r.db.Model(&models.Reimbursement{}).
		Where("team_id = ? AND adder_id = ? AND status IN ?", teamID, userID, []string{"Approved", "Paid"}).
		Count(&count).Error
	log.Printf("[DEBUG] CountBlockingRecords: teamID=%d, userID=%d, count=%d, err=%v", teamID, userID, count, err)
	return count, err
}

// DeleteNonBlockingRecords removes Pending/Rejected records for cleanup
func (r *ReimbursementRepository) DeleteNonBlockingRecords(teamID, userID int) error {
	return r.db.Where("team_id = ? AND adder_id = ? AND status IN ?",
		teamID, userID, []string{"Pending", "Rejected"}).
		Delete(&models.Reimbursement{}).Error
}
