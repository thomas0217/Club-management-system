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

// DeleteWithValidation performs safety check before deletion
// It blocks deletion if the member has Approved/Paid reimbursements
// It cleans up Pending/Rejected records before removing the member
func (s *TeamUserService) DeleteWithValidation(teamID, userID int) error {
	// Step 1: Check for blocking records (Approved/Paid)
	count, err := s.reimRepo.CountBlockingRecords(teamID, userID)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrMemberHasFinancialRecords
	}

	// Step 2: Cleanup non-blocking records (Pending/Rejected)
	if err := s.reimRepo.DeleteNonBlockingRecords(teamID, userID); err != nil {
		return err
	}

	// Step 3: Delete team_user
	return s.repo.Delete(teamID, userID)
}

// CheckCanRemove returns true if the user can be removed from the team (no Approved/Paid records)
func (s *TeamUserService) CheckCanRemove(teamID, userID int) (bool, error) {
	count, err := s.reimRepo.CountBlockingRecords(teamID, userID)
	if err != nil {
		return false, err
	}
	return count == 0, nil
}
