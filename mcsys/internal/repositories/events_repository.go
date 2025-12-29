package repositories

import (
	"database/sql"
	"mcsys/internal/models"

	"github.com/lib/pq"
)

type EventRepository struct {
	db *sql.DB
}

func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(event *models.Event) error {
	err := r.db.QueryRow(`
		INSERT INTO events (name, description, event_time)
		VALUES ($1, $2, $3)
		RETURNING id
	`, event.Name, event.Description, event.EventTime).Scan(&event.ID)
	return err
}

func (r *EventRepository) GetAll() ([]models.Event, error) {
	// Get all events first
	eventRows, err := r.db.Query(`SELECT id, name, description, event_time FROM events ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer eventRows.Close()

	var events []models.Event
	var eventIDs []int

	for eventRows.Next() {
		var e models.Event
		var description sql.NullString
		var eventTime sql.NullTime
		if err := eventRows.Scan(&e.ID, &e.Name, &description, &eventTime); err != nil {
			return nil, err
		}
		e.Description = description.String
		if eventTime.Valid {
			e.EventTime = eventTime.Time
		}
		e.Teams = []models.Team{}
		events = append(events, e)
		eventIDs = append(eventIDs, e.ID)
	}

	if err := eventRows.Err(); err != nil {
		return nil, err
	}

	if len(eventIDs) == 0 {
		return events, nil
	}

	// Create a map for quick event lookup
	eventsMap := make(map[int]int) // eventID -> index in events slice
	for i, e := range events {
		eventsMap[e.ID] = i
	}

	// Get all teams for these events
	teamRows, err := r.db.Query(`
		SELECT id, name, budget, event_id 
		FROM teams 
		WHERE event_id = ANY($1)
		ORDER BY id
	`, pq.Array(eventIDs))
	if err != nil {
		return nil, err
	}
	defer teamRows.Close()

	var teamIDs []int
	teamsMap := make(map[int]int) // teamID -> eventIndex

	for teamRows.Next() {
		var t models.Team
		var eventID sql.NullInt64
		if err := teamRows.Scan(&t.ID, &t.Name, &t.Budget, &eventID); err != nil {
			return nil, err
		}
		if eventID.Valid {
			t.EventID = int(eventID.Int64)
		}
		t.TeamUsers = []models.TeamUser{}

		if idx, ok := eventsMap[t.EventID]; ok {
			teamsMap[t.ID] = len(events[idx].Teams)
			events[idx].Teams = append(events[idx].Teams, t)
			teamIDs = append(teamIDs, t.ID)
		}
	}

	if err := teamRows.Err(); err != nil {
		return nil, err
	}

	if len(teamIDs) == 0 {
		return events, nil
	}

	// Get all team_users with user data
	tuRows, err := r.db.Query(`
		SELECT tu.team_id, tu.user_id, u.id, u.name, u.school, u.leader_title, u.account, u.bank_account, u.role_id,
		       t.event_id
		FROM team_users tu
		JOIN users u ON tu.user_id = u.id
		JOIN teams t ON tu.team_id = t.id
		WHERE tu.team_id = ANY($1)
		ORDER BY tu.team_id, tu.user_id
	`, pq.Array(teamIDs))
	if err != nil {
		return nil, err
	}
	defer tuRows.Close()

	for tuRows.Next() {
		var tu models.TeamUser
		var userName, school, leaderTitle, bankAccount sql.NullString
		var roleID, eventID sql.NullInt64
		if err := tuRows.Scan(&tu.TeamID, &tu.UserID, &tu.User.ID, &userName, &school, &leaderTitle, &tu.User.Account, &bankAccount, &roleID, &eventID); err != nil {
			return nil, err
		}
		tu.User.Name = userName.String
		tu.User.School = school.String
		tu.User.LeaderTitle = leaderTitle.String
		tu.User.BankAccount = bankAccount.String
		if roleID.Valid {
			tu.User.RoleID = int(roleID.Int64)
		}

		// Find the event and team, then add the team_user
		if eventID.Valid {
			if eventIdx, ok := eventsMap[int(eventID.Int64)]; ok {
				for i := range events[eventIdx].Teams {
					if events[eventIdx].Teams[i].ID == tu.TeamID {
						events[eventIdx].Teams[i].TeamUsers = append(events[eventIdx].Teams[i].TeamUsers, tu)
						break
					}
				}
			}
		}
	}

	if err := tuRows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (r *EventRepository) GetByID(id int) (*models.Event, error) {
	var e models.Event
	var description sql.NullString
	var eventTime sql.NullTime

	err := r.db.QueryRow(`SELECT id, name, description, event_time FROM events WHERE id = $1`, id).
		Scan(&e.ID, &e.Name, &description, &eventTime)
	if err != nil {
		return nil, err
	}
	e.Description = description.String
	if eventTime.Valid {
		e.EventTime = eventTime.Time
	}
	e.Teams = []models.Team{}

	// Get teams for this event
	teamRows, err := r.db.Query(`SELECT id, name, budget, event_id FROM teams WHERE event_id = $1 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer teamRows.Close()

	var teamIDs []int
	for teamRows.Next() {
		var t models.Team
		var eventID sql.NullInt64
		if err := teamRows.Scan(&t.ID, &t.Name, &t.Budget, &eventID); err != nil {
			return nil, err
		}
		if eventID.Valid {
			t.EventID = int(eventID.Int64)
		}
		t.TeamUsers = []models.TeamUser{}
		e.Teams = append(e.Teams, t)
		teamIDs = append(teamIDs, t.ID)
	}

	if err := teamRows.Err(); err != nil {
		return nil, err
	}

	if len(teamIDs) == 0 {
		return &e, nil
	}

	// Get team_users for all teams in this event with user data
	tuRows, err := r.db.Query(`
		SELECT tu.team_id, tu.user_id, u.id, u.name, u.school, u.leader_title, u.account, u.bank_account, u.role_id
		FROM team_users tu
		JOIN users u ON tu.user_id = u.id
		WHERE tu.team_id = ANY($1)
		ORDER BY tu.team_id, tu.user_id
	`, pq.Array(teamIDs))
	if err != nil {
		return nil, err
	}
	defer tuRows.Close()

	for tuRows.Next() {
		var tu models.TeamUser
		var userName, school, leaderTitle, bankAccount sql.NullString
		var roleID sql.NullInt64
		if err := tuRows.Scan(&tu.TeamID, &tu.UserID, &tu.User.ID, &userName, &school, &leaderTitle, &tu.User.Account, &bankAccount, &roleID); err != nil {
			return nil, err
		}
		tu.User.Name = userName.String
		tu.User.School = school.String
		tu.User.LeaderTitle = leaderTitle.String
		tu.User.BankAccount = bankAccount.String
		if roleID.Valid {
			tu.User.RoleID = int(roleID.Int64)
		}

		// Find the team and add the team_user
		for i := range e.Teams {
			if e.Teams[i].ID == tu.TeamID {
				e.Teams[i].TeamUsers = append(e.Teams[i].TeamUsers, tu)
				break
			}
		}
	}

	if err := tuRows.Err(); err != nil {
		return nil, err
	}

	return &e, nil
}

func (r *EventRepository) Update(event *models.Event) error {
	_, err := r.db.Exec(`UPDATE events SET name = $1, description = $2, event_time = $3 WHERE id = $4`,
		event.Name, event.Description, event.EventTime, event.ID)
	return err
}

func (r *EventRepository) Delete(id int) error {
	// Start transaction for cascading delete
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Get all teams for this event
	teamRows, err := tx.Query(`SELECT id FROM teams WHERE event_id = $1`, id)
	if err != nil {
		return err
	}
	var teamIDs []int
	for teamRows.Next() {
		var teamID int
		if err := teamRows.Scan(&teamID); err != nil {
			teamRows.Close()
			return err
		}
		teamIDs = append(teamIDs, teamID)
	}
	teamRows.Close()

	// 2. Delete TeamUsers for these teams
	for _, teamID := range teamIDs {
		_, err = tx.Exec(`DELETE FROM team_users WHERE team_id = $1`, teamID)
		if err != nil {
			return err
		}
	}

	// 3. Delete Teams
	_, err = tx.Exec(`DELETE FROM teams WHERE event_id = $1`, id)
	if err != nil {
		return err
	}

	// 4. Get all reimbursements for this event
	reimRows, err := tx.Query(`SELECT id FROM reimbursements WHERE event_id = $1`, id)
	if err != nil {
		return err
	}
	var reimIDs []int
	for reimRows.Next() {
		var reimID int
		if err := reimRows.Scan(&reimID); err != nil {
			reimRows.Close()
			return err
		}
		reimIDs = append(reimIDs, reimID)
	}
	reimRows.Close()

	// 5. Delete Receipts for these reimbursements
	for _, reimID := range reimIDs {
		_, err = tx.Exec(`DELETE FROM receipts WHERE reim_id = $1`, reimID)
		if err != nil {
			return err
		}
	}

	// 6. Delete Reimbursements
	_, err = tx.Exec(`DELETE FROM reimbursements WHERE event_id = $1`, id)
	if err != nil {
		return err
	}

	// 7. Delete Transactions
	_, err = tx.Exec(`DELETE FROM transactions WHERE event_id = $1`, id)
	if err != nil {
		return err
	}

	// 8. Finally delete the Event
	_, err = tx.Exec(`DELETE FROM events WHERE id = $1`, id)
	if err != nil {
		return err
	}

	return tx.Commit()
}
