package repositories

import (
	"mcsys/internal/models"

	"gorm.io/gorm"
)

type TeamRepository struct {
	db *gorm.DB
}

func NewTeamRepository(db *gorm.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) Create(team *models.Team) error {
	return r.db.Create(team).Error
}

func (r *TeamRepository) GetAll() ([]models.Team, error) {
	var teams []models.Team
	err := r.db.Find(&teams).Error
	return teams, err
}

func (r *TeamRepository) GetByID(id int) (*models.Team, error) {
	var team models.Team
	err := r.db.First(&team, id).Error
	return &team, err
}

func (r *TeamRepository) Update(team *models.Team) error {
	return r.db.Save(team).Error
}

func (r *TeamRepository) Delete(id int) error {
	return r.db.Delete(&models.Team{}, id).Error
}

// CalculateTeamSpending aggregates reimbursement amounts by status for a team
func (r *TeamRepository) CalculateTeamSpending(teamID int) (totalSpent, totalApproved, totalPending float64, err error) {
	// Calculate total spent (Paid + Approved status)
	// Note: Both Paid and Approved count as "spent" because approved funds are committed
	err = r.db.Model(&models.Reimbursement{}).
		Where("team_id = ? AND (status = ? OR status = ?) AND is_archived = ?", teamID, "Paid", "Approved", false).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&totalSpent).Error
	if err != nil {
		return 0, 0, 0, err
	}

	// totalApproved is now included in totalSpent, so we set it to 0
	// (keeping the field for API compatibility but not using it separately)
	totalApproved = 0

	// Calculate total pending
	err = r.db.Model(&models.Reimbursement{}).
		Where("team_id = ? AND status = ? AND is_archived = ?", teamID, "Pending", false).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&totalPending).Error
	if err != nil {
		return 0, 0, 0, err
	}

	return totalSpent, totalApproved, totalPending, nil
}
