package repositories

import (
	"database/sql"
	"mcsys/internal/models"
)

type PermissionRoleRepository struct {
	db *sql.DB
}

func NewPermissionRoleRepository(db *sql.DB) *PermissionRoleRepository {
	return &PermissionRoleRepository{db: db}
}

func (r *PermissionRoleRepository) Create(permissionRole *models.PermissionRole) error {
	_, err := r.db.Exec(`
		INSERT INTO permission_roles (role_id, permission_id)
		VALUES ($1, $2)
	`, permissionRole.RoleID, permissionRole.PermissionID)
	return err
}

func (r *PermissionRoleRepository) GetAll() ([]models.PermissionRole, error) {
	rows, err := r.db.Query(`SELECT role_id, permission_id FROM permission_roles ORDER BY role_id, permission_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissionRoles []models.PermissionRole
	for rows.Next() {
		var pr models.PermissionRole
		if err := rows.Scan(&pr.RoleID, &pr.PermissionID); err != nil {
			return nil, err
		}
		permissionRoles = append(permissionRoles, pr)
	}

	return permissionRoles, rows.Err()
}

func (r *PermissionRoleRepository) GetByID(roleID, permissionID int) (*models.PermissionRole, error) {
	var pr models.PermissionRole
	err := r.db.QueryRow(`
		SELECT role_id, permission_id FROM permission_roles 
		WHERE role_id = $1 AND permission_id = $2
	`, roleID, permissionID).Scan(&pr.RoleID, &pr.PermissionID)
	if err != nil {
		return nil, err
	}
	return &pr, nil
}

func (r *PermissionRoleRepository) Update(permissionRole *models.PermissionRole) error {
	// For junction tables with composite PK, update doesn't make much sense
	// This is kept for API compatibility but essentially does nothing meaningful
	_, err := r.db.Exec(`
		UPDATE permission_roles 
		SET role_id = $1, permission_id = $2
		WHERE role_id = $1 AND permission_id = $2
	`, permissionRole.RoleID, permissionRole.PermissionID)
	return err
}

func (r *PermissionRoleRepository) Delete(roleID, permissionID int) error {
	_, err := r.db.Exec(`DELETE FROM permission_roles WHERE role_id = $1 AND permission_id = $2`, roleID, permissionID)
	return err
}
