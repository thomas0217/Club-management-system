package repositories

import (
	"database/sql"
	"mcsys/internal/models"
)

type PermissionRepository struct {
	db *sql.DB
}

func NewPermissionRepository(db *sql.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

func (r *PermissionRepository) Create(permission *models.Permission) error {
	err := r.db.QueryRow(`
		INSERT INTO permissions (target, action, description)
		VALUES ($1, $2, $3)
		RETURNING id
	`, permission.Target, permission.Action, permission.Description).Scan(&permission.ID)
	return err
}

func (r *PermissionRepository) GetAll() ([]models.Permission, error) {
	rows, err := r.db.Query(`SELECT id, target, action, description FROM permissions ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []models.Permission
	for rows.Next() {
		var p models.Permission
		var description sql.NullString
		if err := rows.Scan(&p.ID, &p.Target, &p.Action, &description); err != nil {
			return nil, err
		}
		p.Description = description.String
		permissions = append(permissions, p)
	}

	return permissions, rows.Err()
}

func (r *PermissionRepository) GetByID(id int) (*models.Permission, error) {
	var p models.Permission
	var description sql.NullString
	err := r.db.QueryRow(`SELECT id, target, action, description FROM permissions WHERE id = $1`, id).Scan(&p.ID, &p.Target, &p.Action, &description)
	if err != nil {
		return nil, err
	}
	p.Description = description.String
	return &p, nil
}

func (r *PermissionRepository) Update(permission *models.Permission) error {
	_, err := r.db.Exec(`UPDATE permissions SET target = $1, action = $2, description = $3 WHERE id = $4`,
		permission.Target, permission.Action, permission.Description, permission.ID)
	return err
}

func (r *PermissionRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM permissions WHERE id = $1`, id)
	return err
}
