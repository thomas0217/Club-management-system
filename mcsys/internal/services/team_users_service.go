package services

import (
	"errors"
	"mcsys/internal/models"
	"mcsys/internal/repositories"
)

// ErrMemberHasFinancialRecords is returned when trying to remove a member with Approved/Paid records
var ErrMemberHasFinancialRecords = errors.New("member has processed financial records")

type TeamUserService struct {
	repo     *repositories.TeamUserRepository
	reimRepo *repositories.ReimbursementRepository
}

func NewTeamUserService(repo *repositories.TeamUserRepository, reimRepo *repositories.ReimbursementRepository) *TeamUserService {
	return &TeamUserService{repo: repo, reimRepo: reimRepo}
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

// CheckCanRemove checks if a user can be removed based on financial records
func (s *TeamUserService) CheckCanRemove(teamID, userID int) (bool, error) {
	hasRecords, err := s.reimRepo.HasProcessedRecordsForTeamMember(teamID, userID)
	if err != nil {
		return false, err
	}
	return !hasRecords, nil
}

// DeleteWithValidation checks financial records before removing a member
func (s *TeamUserService) DeleteWithValidation(teamID, userID int) error {
	canRemove, err := s.CheckCanRemove(teamID, userID)
	if err != nil {
		return err
	}
	if !canRemove {
		return ErrMemberHasFinancialRecords
	}
	return s.Delete(teamID, userID)
}
