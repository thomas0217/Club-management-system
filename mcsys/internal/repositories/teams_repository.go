package repositories

import (
	"database/sql"
	"mcsys/internal/models"
)

type TeamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) Create(team *models.Team) error {
	err := r.db.QueryRow(`
		INSERT INTO teams (name, budget, event_id)
		VALUES ($1, $2, $3)
		RETURNING id
	`, team.Name, team.Budget, team.EventID).Scan(&team.ID)
	return err
}

func (r *TeamRepository) GetAll() ([]models.Team, error) {
	rows, err := r.db.Query(`SELECT id, name, budget, event_id FROM teams ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []models.Team
	for rows.Next() {
		var t models.Team
		var eventID sql.NullInt64
		if err := rows.Scan(&t.ID, &t.Name, &t.Budget, &eventID); err != nil {
			return nil, err
		}
		if eventID.Valid {
			t.EventID = int(eventID.Int64)
		}
		teams = append(teams, t)
	}

	return teams, rows.Err()
}

func (r *TeamRepository) GetByID(id int) (*models.Team, error) {
	var t models.Team
	var eventID sql.NullInt64
	err := r.db.QueryRow(`SELECT id, name, budget, event_id FROM teams WHERE id = $1`, id).Scan(&t.ID, &t.Name, &t.Budget, &eventID)
	if err != nil {
		return nil, err
	}
	if eventID.Valid {
		t.EventID = int(eventID.Int64)
	}
	return &t, nil
}

func (r *TeamRepository) Update(team *models.Team) error {
	_, err := r.db.Exec(`UPDATE teams SET name = $1, budget = $2, event_id = $3 WHERE id = $4`,
		team.Name, team.Budget, team.EventID, team.ID)
	return err
}

func (r *TeamRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM teams WHERE id = $1`, id)
	return err
}

// CalculateTeamSpending aggregates reimbursement amounts by status for a team
func (r *TeamRepository) CalculateTeamSpending(teamID int) (totalSpent, totalApproved, totalPending float64, err error) {
	// Calculate total spent (Paid + Approved status)
	err = r.db.QueryRow(`
		SELECT COALESCE(SUM(amount), 0) 
		FROM reimbursements 
		WHERE team_id = $1 AND (status = 'Paid' OR status = 'Approved') AND is_archived = false
	`, teamID).Scan(&totalSpent)
	if err != nil {
		return 0, 0, 0, err
	}

	// totalApproved is included in totalSpent
	totalApproved = 0

	// Calculate total pending
	err = r.db.QueryRow(`
		SELECT COALESCE(SUM(amount), 0) 
		FROM reimbursements 
		WHERE team_id = $1 AND status = 'Pending' AND is_archived = false
	`, teamID).Scan(&totalPending)
	if err != nil {
		return 0, 0, 0, err
	}

	return totalSpent, totalApproved, totalPending, nil
}
