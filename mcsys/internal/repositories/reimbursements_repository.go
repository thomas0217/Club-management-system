package repositories

import (
	"database/sql"
	"mcsys/internal/models"
	"time"

	"github.com/lib/pq"
)

type ReimbursementRepository struct {
	db *sql.DB
}

func NewReimbursementRepository(db *sql.DB) *ReimbursementRepository {
	return &ReimbursementRepository{db: db}
}

func (r *ReimbursementRepository) Create(reimbursement *models.Reimbursement) error {
	err := r.db.QueryRow(`
		INSERT INTO reimbursements (content, amount, status, created_at, adder_id, reim_type, purpose, team_id, event_id, is_archived, archived_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`, reimbursement.Content, reimbursement.Amount, reimbursement.Status, reimbursement.CreatedAt,
		reimbursement.AdderID, reimbursement.ReimType, reimbursement.Purpose, reimbursement.TeamID,
		reimbursement.EventID, reimbursement.IsArchived, reimbursement.ArchivedAt).Scan(&reimbursement.ID)
	return err
}

func (r *ReimbursementRepository) scanReimbursement(rows *sql.Rows) (models.Reimbursement, error) {
	var reim models.Reimbursement
	var content, status, reimType, purpose sql.NullString
	var createdAt, archivedAt sql.NullTime
	var adderID, teamID, eventID sql.NullInt64
	var adderName, adderAccount sql.NullString
	var teamDbID sql.NullInt64
	var teamName sql.NullString
	var teamBudget sql.NullFloat64
	var eventDbID sql.NullInt64
	var eventName sql.NullString

	err := rows.Scan(
		&reim.ID, &content, &reim.Amount, &status, &createdAt, &adderID, &reimType, &purpose,
		&teamID, &eventID, &reim.IsArchived, &archivedAt,
		&adderID, &adderName, &adderAccount,
		&teamDbID, &teamName, &teamBudget,
		&eventDbID, &eventName,
	)
	if err != nil {
		return reim, err
	}

	reim.Content = content.String
	reim.Status = status.String
	reim.ReimType = reimType.String
	reim.Purpose = purpose.String

	if createdAt.Valid {
		reim.CreatedAt = createdAt.Time
	}
	if archivedAt.Valid {
		reim.ArchivedAt = &archivedAt.Time
	}
	if adderID.Valid {
		reim.AdderID = int(adderID.Int64)
	}
	if teamID.Valid {
		tid := int(teamID.Int64)
		reim.TeamID = &tid
	}
	if eventID.Valid {
		eid := int(eventID.Int64)
		reim.EventID = &eid
	}

	if adderID.Valid {
		reim.Adder = models.User{
			ID:      int(adderID.Int64),
			Name:    adderName.String,
			Account: adderAccount.String,
		}
	}

	if teamDbID.Valid {
		reim.Team = models.Team{
			ID:     int(teamDbID.Int64),
			Name:   teamName.String,
			Budget: teamBudget.Float64,
		}
	}

	if eventDbID.Valid {
		reim.Event = models.Event{
			ID:   int(eventDbID.Int64),
			Name: eventName.String,
		}
	}

	return reim, nil
}

func (r *ReimbursementRepository) GetAll(includeArchived bool) ([]models.Reimbursement, error) {
	query := `
		SELECT r.id, r.content, r.amount, r.status, r.created_at, r.adder_id, r.reim_type, r.purpose,
		       r.team_id, r.event_id, r.is_archived, r.archived_at,
		       u.id, u.name, u.account,
		       t.id, t.name, t.budget,
		       e.id, e.name
		FROM reimbursements r
		LEFT JOIN users u ON r.adder_id = u.id
		LEFT JOIN teams t ON r.team_id = t.id
		LEFT JOIN events e ON r.event_id = e.id
	`
	if !includeArchived {
		query += ` WHERE r.is_archived = false`
	}
	query += ` ORDER BY r.id`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reimbursements []models.Reimbursement
	var reimIDs []int
	reimMap := make(map[int]int) // reimID -> index in slice

	for rows.Next() {
		reim, err := r.scanReimbursement(rows)
		if err != nil {
			return nil, err
		}
		reim.Receipts = []models.Receipt{} // Initialize empty slice
		reimMap[reim.ID] = len(reimbursements)
		reimIDs = append(reimIDs, reim.ID)
		reimbursements = append(reimbursements, reim)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Batch load receipts for all reimbursements in a single query
	if len(reimIDs) > 0 {
		if err := r.batchLoadReceipts(reimbursements, reimIDs, reimMap); err != nil {
			return nil, err
		}
	}

	return reimbursements, nil
}

func (r *ReimbursementRepository) GetPending() ([]models.Reimbursement, error) {
	rows, err := r.db.Query(`
		SELECT r.id, r.content, r.amount, r.status, r.created_at, r.adder_id, r.reim_type, r.purpose,
		       r.team_id, r.event_id, r.is_archived, r.archived_at,
		       u.id, u.name, u.account,
		       t.id, t.name, t.budget,
		       e.id, e.name
		FROM reimbursements r
		LEFT JOIN users u ON r.adder_id = u.id
		LEFT JOIN teams t ON r.team_id = t.id
		LEFT JOIN events e ON r.event_id = e.id
		WHERE r.status = 'Pending'
		ORDER BY r.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reimbursements []models.Reimbursement
	var reimIDs []int
	reimMap := make(map[int]int)

	for rows.Next() {
		reim, err := r.scanReimbursement(rows)
		if err != nil {
			return nil, err
		}
		reim.Receipts = []models.Receipt{}
		reimMap[reim.ID] = len(reimbursements)
		reimIDs = append(reimIDs, reim.ID)
		reimbursements = append(reimbursements, reim)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Batch load receipts
	if len(reimIDs) > 0 {
		if err := r.batchLoadReceipts(reimbursements, reimIDs, reimMap); err != nil {
			return nil, err
		}
	}

	return reimbursements, nil
}

func (r *ReimbursementRepository) GetByID(id int) (*models.Reimbursement, error) {
	var reim models.Reimbursement
	var content, status, reimType, purpose sql.NullString
	var createdAt, archivedAt sql.NullTime
	var adderID, teamID, eventID sql.NullInt64
	var adderName, adderAccount sql.NullString
	var teamDbID sql.NullInt64
	var teamName sql.NullString
	var teamBudget sql.NullFloat64
	var eventDbID sql.NullInt64
	var eventName sql.NullString

	err := r.db.QueryRow(`
		SELECT r.id, r.content, r.amount, r.status, r.created_at, r.adder_id, r.reim_type, r.purpose,
		       r.team_id, r.event_id, r.is_archived, r.archived_at,
		       u.id, u.name, u.account,
		       t.id, t.name, t.budget,
		       e.id, e.name
		FROM reimbursements r
		LEFT JOIN users u ON r.adder_id = u.id
		LEFT JOIN teams t ON r.team_id = t.id
		LEFT JOIN events e ON r.event_id = e.id
		WHERE r.id = $1
	`, id).Scan(
		&reim.ID, &content, &reim.Amount, &status, &createdAt, &adderID, &reimType, &purpose,
		&teamID, &eventID, &reim.IsArchived, &archivedAt,
		&adderID, &adderName, &adderAccount,
		&teamDbID, &teamName, &teamBudget,
		&eventDbID, &eventName,
	)
	if err != nil {
		return nil, err
	}

	reim.Content = content.String
	reim.Status = status.String
	reim.ReimType = reimType.String
	reim.Purpose = purpose.String

	if createdAt.Valid {
		reim.CreatedAt = createdAt.Time
	}
	if archivedAt.Valid {
		reim.ArchivedAt = &archivedAt.Time
	}
	if adderID.Valid {
		reim.AdderID = int(adderID.Int64)
	}
	if teamID.Valid {
		tid := int(teamID.Int64)
		reim.TeamID = &tid
	}
	if eventID.Valid {
		eid := int(eventID.Int64)
		reim.EventID = &eid
	}

	if adderID.Valid {
		reim.Adder = models.User{
			ID:      int(adderID.Int64),
			Name:    adderName.String,
			Account: adderAccount.String,
		}
	}

	if teamDbID.Valid {
		reim.Team = models.Team{
			ID:     int(teamDbID.Int64),
			Name:   teamName.String,
			Budget: teamBudget.Float64,
		}
	}

	if eventDbID.Valid {
		reim.Event = models.Event{
			ID:   int(eventDbID.Int64),
			Name: eventName.String,
		}
	}

	// Get receipts for this reimbursement
	receiptRows, err := r.db.Query(`SELECT id, path, uploaded, reim_id FROM receipts WHERE reim_id = $1 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer receiptRows.Close()

	reim.Receipts = []models.Receipt{}
	for receiptRows.Next() {
		var rec models.Receipt
		var path sql.NullString
		var uploaded sql.NullTime
		if err := receiptRows.Scan(&rec.ID, &path, &uploaded, &rec.ReimID); err != nil {
			return nil, err
		}
		rec.Path = path.String
		if uploaded.Valid {
			rec.Uploaded = uploaded.Time
		}
		reim.Receipts = append(reim.Receipts, rec)
	}

	return &reim, nil
}

func (r *ReimbursementRepository) Update(reimbursement *models.Reimbursement) error {
	_, err := r.db.Exec(`
		UPDATE reimbursements 
		SET content = $1, amount = $2, status = $3, created_at = $4, adder_id = $5, 
		    reim_type = $6, purpose = $7, team_id = $8, event_id = $9, is_archived = $10, archived_at = $11
		WHERE id = $12
	`, reimbursement.Content, reimbursement.Amount, reimbursement.Status, reimbursement.CreatedAt,
		reimbursement.AdderID, reimbursement.ReimType, reimbursement.Purpose, reimbursement.TeamID,
		reimbursement.EventID, reimbursement.IsArchived, reimbursement.ArchivedAt, reimbursement.ID)
	return err
}

func (r *ReimbursementRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM reimbursements WHERE id = $1`, id)
	return err
}

func (r *ReimbursementRepository) SetArchived(id int, archived bool) error {
	var archivedAt interface{}
	if archived {
		archivedAt = time.Now()
	} else {
		archivedAt = nil
	}

	_, err := r.db.Exec(`UPDATE reimbursements SET is_archived = $1, archived_at = $2 WHERE id = $3`,
		archived, archivedAt, id)
	return err
}

func (r *ReimbursementRepository) GetByAdderID(adderID uint, includeArchived bool) ([]models.Reimbursement, error) {
	query := `
		SELECT r.id, r.content, r.amount, r.status, r.created_at, r.adder_id, r.reim_type, r.purpose,
		       r.team_id, r.event_id, r.is_archived, r.archived_at,
		       u.id, u.name, u.account,
		       t.id, t.name, t.budget,
		       e.id, e.name
		FROM reimbursements r
		LEFT JOIN users u ON r.adder_id = u.id
		LEFT JOIN teams t ON r.team_id = t.id
		LEFT JOIN events e ON r.event_id = e.id
		WHERE r.adder_id = $1
	`
	if !includeArchived {
		query += ` AND r.is_archived = false`
	}
	query += ` ORDER BY r.id`

	rows, err := r.db.Query(query, adderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reimbursements []models.Reimbursement
	var reimIDs []int
	reimMap := make(map[int]int)

	for rows.Next() {
		reim, err := r.scanReimbursement(rows)
		if err != nil {
			return nil, err
		}
		reim.Receipts = []models.Receipt{}
		reimMap[reim.ID] = len(reimbursements)
		reimIDs = append(reimIDs, reim.ID)
		reimbursements = append(reimbursements, reim)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Batch load receipts
	if len(reimIDs) > 0 {
		if err := r.batchLoadReceipts(reimbursements, reimIDs, reimMap); err != nil {
			return nil, err
		}
	}

	return reimbursements, nil
}

func (r *ReimbursementRepository) IsOwner(id uint, adderID uint) (bool, error) {
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(*) FROM reimbursements 
		WHERE id = $1 AND adder_id = $2
	`, id, adderID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ReimbursementRepository) GetAllByAdder(adderID uint, includeArchived bool) ([]models.Reimbursement, error) {
	return r.GetByAdderID(adderID, includeArchived)
}

func (r *ReimbursementRepository) GetPendingByAdder(adderID uint) ([]models.Reimbursement, error) {
	rows, err := r.db.Query(`
		SELECT r.id, r.content, r.amount, r.status, r.created_at, r.adder_id, r.reim_type, r.purpose,
		       r.team_id, r.event_id, r.is_archived, r.archived_at,
		       u.id, u.name, u.account,
		       t.id, t.name, t.budget,
		       e.id, e.name
		FROM reimbursements r
		LEFT JOIN users u ON r.adder_id = u.id
		LEFT JOIN teams t ON r.team_id = t.id
		LEFT JOIN events e ON r.event_id = e.id
		WHERE r.adder_id = $1 AND r.status = 'Pending' AND r.is_archived = false
		ORDER BY r.id
	`, adderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reimbursements []models.Reimbursement
	var reimIDs []int
	reimMap := make(map[int]int)

	for rows.Next() {
		reim, err := r.scanReimbursement(rows)
		if err != nil {
			return nil, err
		}
		reim.Receipts = []models.Receipt{}
		reimMap[reim.ID] = len(reimbursements)
		reimIDs = append(reimIDs, reim.ID)
		reimbursements = append(reimbursements, reim)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Batch load receipts
	if len(reimIDs) > 0 {
		if err := r.batchLoadReceipts(reimbursements, reimIDs, reimMap); err != nil {
			return nil, err
		}
	}

	return reimbursements, nil
}

// HasProcessedRecordsForTeamMember checks if a user has any Approved or Paid reimbursements for a specific team
func (r *ReimbursementRepository) HasProcessedRecordsForTeamMember(teamID, userID int) (bool, error) {
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(*) FROM reimbursements 
		WHERE team_id = $1 AND adder_id = $2 AND status IN ('Approved', 'Paid')
	`, teamID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// loadReceiptsForReimbursement loads all receipts for a given reimbursement ID
func (r *ReimbursementRepository) loadReceiptsForReimbursement(reimID int) ([]models.Receipt, error) {
	rows, err := r.db.Query(`SELECT id, path, uploaded, reim_id FROM receipts WHERE reim_id = $1 ORDER BY id`, reimID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var receipts []models.Receipt
	for rows.Next() {
		var rec models.Receipt
		var path sql.NullString
		var uploaded sql.NullTime
		if err := rows.Scan(&rec.ID, &path, &uploaded, &rec.ReimID); err != nil {
			return nil, err
		}
		rec.Path = path.String
		if uploaded.Valid {
			rec.Uploaded = uploaded.Time
		}
		receipts = append(receipts, rec)
	}

	return receipts, rows.Err()
}

// batchLoadReceipts loads receipts for all reimbursements in a single query
func (r *ReimbursementRepository) batchLoadReceipts(reimbursements []models.Reimbursement, reimIDs []int, reimMap map[int]int) error {
	if len(reimIDs) == 0 {
		return nil
	}

	rows, err := r.db.Query(`
		SELECT id, path, uploaded, reim_id 
		FROM receipts 
		WHERE reim_id = ANY($1) 
		ORDER BY reim_id, id
	`, pq.Array(reimIDs))
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var rec models.Receipt
		var path sql.NullString
		var uploaded sql.NullTime
		if err := rows.Scan(&rec.ID, &path, &uploaded, &rec.ReimID); err != nil {
			return err
		}
		rec.Path = path.String
		if uploaded.Valid {
			rec.Uploaded = uploaded.Time
		}

		// Add to the correct reimbursement
		if idx, ok := reimMap[rec.ReimID]; ok {
			reimbursements[idx].Receipts = append(reimbursements[idx].Receipts, rec)
		}
	}

	return rows.Err()
}
