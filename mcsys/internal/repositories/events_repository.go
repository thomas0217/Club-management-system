package repositories

import (
	"mcsys/internal/models"

	"gorm.io/gorm"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(event *models.Event) error {
	return r.db.Create(event).Error
}

func (r *EventRepository) GetAll() ([]models.Event, error) {
	var events []models.Event
	err := r.db.Preload("Teams.TeamUsers.User").Find(&events).Error
	return events, err
}

func (r *EventRepository) GetByID(id int) (*models.Event, error) {
	var event models.Event
	err := r.db.Preload("Teams.TeamUsers.User").First(&event, id).Error
	return &event, err
}

func (r *EventRepository) Update(event *models.Event) error {
	return r.db.Save(event).Error
}

func (r *EventRepository) Delete(id int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 1. Get all teams for this event
		var teams []models.Team
		if err := tx.Where("event_id = ?", id).Find(&teams).Error; err != nil {
			return err
		}

		// 2. Delete TeamUsers for these teams
		for _, team := range teams {
			if err := tx.Where("team_id = ?", team.ID).Delete(&models.TeamUser{}).Error; err != nil {
				return err
			}
		}

		// 3. Delete Teams
		if err := tx.Where("event_id = ?", id).Delete(&models.Team{}).Error; err != nil {
			return err
		}

		// 4. Get all reimbursements for this event
		var reimbursements []models.Reimbursement
		if err := tx.Where("event_id = ?", id).Find(&reimbursements).Error; err != nil {
			return err
		}

		// 5. Delete Receipts for these reimbursements
		for _, reim := range reimbursements {
			if err := tx.Where("reim_id = ?", reim.ID).Delete(&models.Receipt{}).Error; err != nil {
				return err
			}
		}

		// 6. Delete Reimbursements
		if err := tx.Where("event_id = ?", id).Delete(&models.Reimbursement{}).Error; err != nil {
			return err
		}

		// 7. Delete Transactions
		if err := tx.Where("event_id = ?", id).Delete(&models.Transaction{}).Error; err != nil {
			return err
		}

		// 8. Finally delete the Event
		if err := tx.Delete(&models.Event{}, id).Error; err != nil {
			return err
		}

		return nil
	})
}
