package services

import (
	"mcsys/internal/models"
	"mcsys/internal/repositories"
)

type EventService struct {
	repo *repositories.EventRepository
}

func NewEventService(repo *repositories.EventRepository) *EventService {
	return &EventService{repo: repo}
}

func (s *EventService) Create(event *models.Event) error {
	return s.repo.Create(event)
}

func (s *EventService) GetAll() ([]models.Event, error) {
	return s.repo.GetAll()
}

func (s *EventService) GetByID(id int) (*models.Event, error) {
	return s.repo.GetByID(id)
}

func (s *EventService) Update(event *models.Event) error {
	return s.repo.Update(event)
}

func (s *EventService) Delete(id int) error {
	return s.repo.Delete(id)
}
