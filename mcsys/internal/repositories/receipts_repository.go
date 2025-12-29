package repositories

import (
	"database/sql"
	"mcsys/internal/models"
)

type ReceiptRepository struct {
	db *sql.DB
}

func NewReceiptRepository(db *sql.DB) *ReceiptRepository {
	return &ReceiptRepository{db: db}
}

func (r *ReceiptRepository) Create(receipt *models.Receipt) error {
	err := r.db.QueryRow(`
		INSERT INTO receipts (path, uploaded, reim_id)
		VALUES ($1, $2, $3)
		RETURNING id
	`, receipt.Path, receipt.Uploaded, receipt.ReimID).Scan(&receipt.ID)
	return err
}

func (r *ReceiptRepository) GetAll() ([]models.Receipt, error) {
	rows, err := r.db.Query(`SELECT id, path, uploaded, reim_id FROM receipts ORDER BY id`)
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

func (r *ReceiptRepository) GetByID(id int) (*models.Receipt, error) {
	var rec models.Receipt
	var path sql.NullString
	var uploaded sql.NullTime

	err := r.db.QueryRow(`SELECT id, path, uploaded, reim_id FROM receipts WHERE id = $1`, id).
		Scan(&rec.ID, &path, &uploaded, &rec.ReimID)
	if err != nil {
		return nil, err
	}
	rec.Path = path.String
	if uploaded.Valid {
		rec.Uploaded = uploaded.Time
	}
	return &rec, nil
}

func (r *ReceiptRepository) Update(receipt *models.Receipt) error {
	_, err := r.db.Exec(`UPDATE receipts SET path = $1, uploaded = $2, reim_id = $3 WHERE id = $4`,
		receipt.Path, receipt.Uploaded, receipt.ReimID, receipt.ID)
	return err
}

func (r *ReceiptRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM receipts WHERE id = $1`, id)
	return err
}

// GetByReimID returns all receipts for a given reimbursement
func (r *ReceiptRepository) GetByReimID(reimID int) ([]models.Receipt, error) {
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

func (r *ReceiptRepository) GetByReimbursementID(reimID int) ([]models.Receipt, error) {
	var receipts []models.Receipt
	err := r.db.Where("reim_id = ?", reimID).Find(&receipts).Error
	return receipts, err
}

func (r *ReceiptRepository) DeleteByReimbursementID(reimID int) error {
	return r.db.Where("reim_id = ?", reimID).Delete(&models.Receipt{}).Error
}
