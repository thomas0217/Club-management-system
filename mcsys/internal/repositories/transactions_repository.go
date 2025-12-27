package repositories

import (
	"database/sql"
	"mcsys/internal/models"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(transaction *models.Transaction) error {
	err := r.db.QueryRow(`
		INSERT INTO transactions (trans_name, trans_type, amount, created_at, operator_id, event_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, transaction.TransName, transaction.TransType, transaction.Amount, transaction.CreatedAt, transaction.OperatorID, transaction.EventID).Scan(&transaction.ID)
	return err
}

func (r *TransactionRepository) GetAll() ([]models.Transaction, error) {
	rows, err := r.db.Query(`
		SELECT t.id, t.trans_name, t.trans_type, t.amount, t.created_at, t.operator_id, t.event_id,
		       u.id, u.name, u.account,
		       e.id, e.name
		FROM transactions t
		LEFT JOIN users u ON t.operator_id = u.id
		LEFT JOIN events e ON t.event_id = e.id
		ORDER BY t.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		var operatorID, eventID sql.NullInt64
		var createdAt sql.NullTime
		var transName, transType sql.NullString
		var operatorUserID sql.NullInt64
		var operatorName, operatorAccount sql.NullString
		var eventDbID sql.NullInt64
		var eventName sql.NullString

		err := rows.Scan(
			&t.ID, &transName, &transType, &t.Amount, &createdAt, &operatorID, &eventID,
			&operatorUserID, &operatorName, &operatorAccount,
			&eventDbID, &eventName,
		)
		if err != nil {
			return nil, err
		}

		t.TransName = transName.String
		t.TransType = transType.String
		if createdAt.Valid {
			t.CreatedAt = createdAt.Time
		}
		if operatorID.Valid {
			t.OperatorID = int(operatorID.Int64)
		}
		if eventID.Valid {
			eid := int(eventID.Int64)
			t.EventID = &eid
		}

		if operatorUserID.Valid {
			t.Operator = models.User{
				ID:      int(operatorUserID.Int64),
				Name:    operatorName.String,
				Account: operatorAccount.String,
			}
		}

		if eventDbID.Valid {
			t.Event = models.Event{
				ID:   int(eventDbID.Int64),
				Name: eventName.String,
			}
		}

		transactions = append(transactions, t)
	}

	return transactions, rows.Err()
}

func (r *TransactionRepository) GetByID(id int) (*models.Transaction, error) {
	var t models.Transaction
	var operatorID, eventID sql.NullInt64
	var createdAt sql.NullTime
	var transName, transType sql.NullString
	var operatorUserID sql.NullInt64
	var operatorName, operatorAccount sql.NullString
	var eventDbID sql.NullInt64
	var eventName sql.NullString

	err := r.db.QueryRow(`
		SELECT t.id, t.trans_name, t.trans_type, t.amount, t.created_at, t.operator_id, t.event_id,
		       u.id, u.name, u.account,
		       e.id, e.name
		FROM transactions t
		LEFT JOIN users u ON t.operator_id = u.id
		LEFT JOIN events e ON t.event_id = e.id
		WHERE t.id = $1
	`, id).Scan(
		&t.ID, &transName, &transType, &t.Amount, &createdAt, &operatorID, &eventID,
		&operatorUserID, &operatorName, &operatorAccount,
		&eventDbID, &eventName,
	)
	if err != nil {
		return nil, err
	}

	t.TransName = transName.String
	t.TransType = transType.String
	if createdAt.Valid {
		t.CreatedAt = createdAt.Time
	}
	if operatorID.Valid {
		t.OperatorID = int(operatorID.Int64)
	}
	if eventID.Valid {
		eid := int(eventID.Int64)
		t.EventID = &eid
	}

	if operatorUserID.Valid {
		t.Operator = models.User{
			ID:      int(operatorUserID.Int64),
			Name:    operatorName.String,
			Account: operatorAccount.String,
		}
	}

	if eventDbID.Valid {
		t.Event = models.Event{
			ID:   int(eventDbID.Int64),
			Name: eventName.String,
		}
	}

	return &t, nil
}

func (r *TransactionRepository) Update(transaction *models.Transaction) error {
	_, err := r.db.Exec(`
		UPDATE transactions 
		SET trans_name = $1, trans_type = $2, amount = $3, created_at = $4, operator_id = $5, event_id = $6
		WHERE id = $7
	`, transaction.TransName, transaction.TransType, transaction.Amount, transaction.CreatedAt, transaction.OperatorID, transaction.EventID, transaction.ID)
	return err
}

func (r *TransactionRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM transactions WHERE id = $1`, id)
	return err
}
