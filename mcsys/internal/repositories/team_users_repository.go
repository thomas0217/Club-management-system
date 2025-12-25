package repositories

import (
	"mcsys/internal/models"

	"gorm.io/gorm"
)

type TeamUserRepository struct {
	db *gorm.DB
}

func NewTeamUserRepository(db *gorm.DB) *TeamUserRepository {
	return &TeamUserRepository{db: db}
}

func (r *TeamUserRepository) Create(teamUser *models.TeamUser) error {
	return r.db.Create(teamUser).Error
}

func (r *TeamUserRepository) GetAll() ([]models.TeamUser, error) {
	var teamUsers []models.TeamUser
	err := r.db.Find(&teamUsers).Error
	return teamUsers, err
}

func (r *TeamUserRepository) GetByID(teamID, userID int) (*models.TeamUser, error) {
	var teamUser models.TeamUser
	err := r.db.Where("team_id = ? AND user_id = ?", teamID, userID).First(&teamUser).Error
	return &teamUser, err
}

func (r *TeamUserRepository) Update(teamUser *models.TeamUser) error {
	return r.db.Save(teamUser).Error
}

func (r *TeamUserRepository) Delete(teamID, userID int) error {
	return r.db.Where("team_id = ? AND user_id = ?", teamID, userID).Delete(&models.TeamUser{}).Error
}

// IsUserInTeam checks if a user is a member of a specific team
func (r *TeamUserRepository) IsUserInTeam(teamID, userID int) (bool, error) {
	var count int64
	err := r.db.Model(&models.TeamUser{}).Where("team_id = ? AND user_id = ?", teamID, userID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetTeamsByUserID returns all teams a user belongs to, with Team data preloaded
func (r *TeamUserRepository) GetTeamsByUserID(userID int) ([]models.TeamUser, error) {
	var teamUsers []models.TeamUser
	err := r.db.Preload("Team").Where("user_id = ?", userID).Find(&teamUsers).Error
	return teamUsers, err
}
