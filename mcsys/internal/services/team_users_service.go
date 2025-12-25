package services

import (
	"mcsys/internal/models"
	"mcsys/internal/repositories"
)

type TeamUserService struct {
	repo *repositories.TeamUserRepository
}

func NewTeamUserService(repo *repositories.TeamUserRepository) *TeamUserService {
	return &TeamUserService{repo: repo}
}

func (s *TeamUserService) Create(teamUser *models.TeamUser) error {
	return s.repo.Create(teamUser)
}

func (s *TeamUserService) GetAll() ([]models.TeamUser, error) {
	return s.repo.GetAll()
}

func (s *TeamUserService) GetByID(teamID, userID int) (*models.TeamUser, error) {
	return s.repo.GetByID(teamID, userID)
}

func (s *TeamUserService) Update(teamUser *models.TeamUser) error {
	return s.repo.Update(teamUser)
}

func (s *TeamUserService) Delete(teamID, userID int) error {
	return s.repo.Delete(teamID, userID)
}

// IsUserInTeam checks if a user is a member of a specific team
func (s *TeamUserService) IsUserInTeam(teamID, userID int) (bool, error) {
	return s.repo.IsUserInTeam(teamID, userID)
}

// GetTeamsByUserID returns all teams a user belongs to
func (s *TeamUserService) GetTeamsByUserID(userID int) ([]models.TeamUser, error) {
	return s.repo.GetTeamsByUserID(userID)
}
