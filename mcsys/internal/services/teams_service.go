package services

import (
	"mcsys/internal/models"
	"mcsys/internal/repositories"
)

type TeamService struct {
	repo *repositories.TeamRepository
}

func NewTeamService(repo *repositories.TeamRepository) *TeamService {
	return &TeamService{repo: repo}
}

func (s *TeamService) Create(team *models.Team) error {
	return s.repo.Create(team)
}

func (s *TeamService) GetAll() ([]models.Team, error) {
	return s.repo.GetAll()
}

func (s *TeamService) GetByID(id int) (*models.Team, error) {
	return s.repo.GetByID(id)
}

func (s *TeamService) Update(team *models.Team) error {
	return s.repo.Update(team)
}

func (s *TeamService) Delete(id int) error {
	return s.repo.Delete(id)
}
