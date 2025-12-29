package repositories

import (
	"database/sql"
	"mcsys/internal/models"
)

type RoleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) Create(role *models.Role) error {
	err := r.db.QueryRow(`
		INSERT INTO roles (name)
		VALUES ($1)
		RETURNING id
	`, role.Name).Scan(&role.ID)
	return err
}

func (r *RoleRepository) GetAll() ([]models.Role, error) {
	rows, err := r.db.Query(`SELECT id, name FROM roles ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(&role.ID, &role.Name); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	return roles, rows.Err()
}

func (r *RoleRepository) GetByID(id int) (*models.Role, error) {
	var role models.Role
	err := r.db.QueryRow(`SELECT id, name FROM roles WHERE id = $1`, id).Scan(&role.ID, &role.Name)
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepository) Update(role *models.Role) error {
	_, err := r.db.Exec(`UPDATE roles SET name = $1 WHERE id = $2`, role.Name, role.ID)
	return err
}

func (r *RoleRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM roles WHERE id = $1`, id)
	return err
}
