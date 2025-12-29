package repositories

import (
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

	q := r.db.Preload("Adder").Preload("Team").Preload("Event").Preload("Receipts").Model(&models.Reimbursement{})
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

// NEW: only mine
func (r *ReimbursementRepository) GetByAdderID(adderID uint, includeArchived bool) ([]models.Reimbursement, error) {
	var rs []models.Reimbursement
	q := r.db.Preload("Adder").Preload("Team").Preload("Event").
		Where("adder_id = ?", adderID)
	if !includeArchived {
		q = q.Where("is_archived = ?", false)
	}
	err := q.Find(&rs).Error
	return rs, err
}

// NEW: owner check
func (r *ReimbursementRepository) IsOwner(id uint, adderID uint) (bool, error) {
	var cnt int64
	err := r.db.Model(&models.Reimbursement{}).
		Where("id = ? AND adder_id = ?", id, adderID).
		Count(&cnt).Error
	return cnt > 0, err
}

func (r *ReimbursementRepository) GetAllByAdder(adderID uint, includeArchived bool) ([]models.Reimbursement, error) {
	var reimbursements []models.Reimbursement
	q := r.db.Preload("Adder").Preload("Team").Preload("Event").Where("adder_id = ?", adderID)
	if !includeArchived {
		q = q.Where("is_archived = ?", false)
	}
	err := q.Find(&reimbursements).Error
	return reimbursements, err
}

func (r *ReimbursementRepository) GetPendingByAdder(adderID uint) ([]models.Reimbursement, error) {
	var reimbursements []models.Reimbursement
	err := r.db.Preload("Adder").Preload("Team").Preload("Event").
		Where("adder_id = ? AND status = ? AND is_archived = ?", adderID, "Pending", false).
		Find(&reimbursements).Error
	return reimbursements, err
}

// HasProcessedRecordsForTeamMember checks if a user has any Approved or Paid reimbursements for a specific team
func (r *ReimbursementRepository) HasProcessedRecordsForTeamMember(teamID, userID int) (bool, error) {
	var count int64
	err := r.db.Model(&models.Reimbursement{}).
		Where("team_id = ? AND adder_id = ? AND status IN ?", teamID, userID, []string{"Approved", "Paid"}).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
