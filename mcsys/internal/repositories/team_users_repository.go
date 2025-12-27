package repositories

import (
	"database/sql"
	"mcsys/internal/models"
)

type TeamUserRepository struct {
	db *sql.DB
}

func NewTeamUserRepository(db *sql.DB) *TeamUserRepository {
	return &TeamUserRepository{db: db}
}

func (r *TeamUserRepository) Create(teamUser *models.TeamUser) error {
	_, err := r.db.Exec(`
		INSERT INTO team_users (team_id, user_id)
		VALUES ($1, $2)
	`, teamUser.TeamID, teamUser.UserID)
	return err
}

func (r *TeamUserRepository) GetAll() ([]models.TeamUser, error) {
	rows, err := r.db.Query(`SELECT team_id, user_id FROM team_users ORDER BY team_id, user_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teamUsers []models.TeamUser
	for rows.Next() {
		var tu models.TeamUser
		if err := rows.Scan(&tu.TeamID, &tu.UserID); err != nil {
			return nil, err
		}
		teamUsers = append(teamUsers, tu)
	}

	return teamUsers, rows.Err()
}

func (r *TeamUserRepository) GetByID(teamID, userID int) (*models.TeamUser, error) {
	var tu models.TeamUser
	err := r.db.QueryRow(`
		SELECT team_id, user_id FROM team_users 
		WHERE team_id = $1 AND user_id = $2
	`, teamID, userID).Scan(&tu.TeamID, &tu.UserID)
	if err != nil {
		return nil, err
	}
	return &tu, nil
}

func (r *TeamUserRepository) Update(teamUser *models.TeamUser) error {
	// For junction tables with composite PK, update doesn't make much sense
	_, err := r.db.Exec(`
		UPDATE team_users 
		SET team_id = $1, user_id = $2
		WHERE team_id = $1 AND user_id = $2
	`, teamUser.TeamID, teamUser.UserID)
	return err
}

func (r *TeamUserRepository) Delete(teamID, userID int) error {
	_, err := r.db.Exec(`DELETE FROM team_users WHERE team_id = $1 AND user_id = $2`, teamID, userID)
	return err
}

// IsUserInTeam checks if a user is a member of a specific team
func (r *TeamUserRepository) IsUserInTeam(teamID, userID int) (bool, error) {
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(*) FROM team_users 
		WHERE team_id = $1 AND user_id = $2
	`, teamID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetTeamsByUserID returns all teams a user belongs to, with Team data preloaded
func (r *TeamUserRepository) GetTeamsByUserID(userID int) ([]models.TeamUser, error) {
	rows, err := r.db.Query(`
		SELECT tu.team_id, tu.user_id, t.id, t.name, t.budget, t.event_id
		FROM team_users tu
		JOIN teams t ON tu.team_id = t.id
		WHERE tu.user_id = $1
		ORDER BY tu.team_id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teamUsers []models.TeamUser
	for rows.Next() {
		var tu models.TeamUser
		var eventID sql.NullInt64
		if err := rows.Scan(&tu.TeamID, &tu.UserID, &tu.Team.ID, &tu.Team.Name, &tu.Team.Budget, &eventID); err != nil {
			return nil, err
		}
		if eventID.Valid {
			tu.Team.EventID = int(eventID.Int64)
		}
		teamUsers = append(teamUsers, tu)
	}

	return teamUsers, rows.Err()
}
