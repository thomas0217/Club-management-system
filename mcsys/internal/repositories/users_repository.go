package repositories

import (
	"database/sql"
	"mcsys/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	err := r.db.QueryRow(`
		INSERT INTO users (name, school, leader_title, account, password, bank_account, role_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, user.Name, user.School, user.LeaderTitle, user.Account, user.Password, user.BankAccount, user.RoleID).Scan(&user.ID)
	return err
}

func (r *UserRepository) GetAll() ([]models.User, error) {
	rows, err := r.db.Query(`
		SELECT u.id, u.name, u.school, u.leader_title, u.account, u.password, u.bank_account, u.role_id,
		       r.id, r.name
		FROM users u
		LEFT JOIN roles r ON u.role_id = r.id
		ORDER BY u.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		var roleID, rID sql.NullInt64
		var roleName sql.NullString
		var name, school, leaderTitle, bankAccount sql.NullString

		err := rows.Scan(
			&u.ID, &name, &school, &leaderTitle, &u.Account, &u.Password, &bankAccount, &roleID,
			&rID, &roleName,
		)
		if err != nil {
			return nil, err
		}

		u.Name = name.String
		u.School = school.String
		u.LeaderTitle = leaderTitle.String
		u.BankAccount = bankAccount.String

		if roleID.Valid {
			u.RoleID = int(roleID.Int64)
		}
		if rID.Valid {
			u.Role = models.Role{
				ID:   int(rID.Int64),
				Name: roleName.String,
			}
		}

		users = append(users, u)
	}

	return users, rows.Err()
}

func (r *UserRepository) GetByID(id int) (*models.User, error) {
	var u models.User
	var roleID, rID sql.NullInt64
	var roleName sql.NullString
	var name, school, leaderTitle, bankAccount sql.NullString

	err := r.db.QueryRow(`
		SELECT u.id, u.name, u.school, u.leader_title, u.account, u.password, u.bank_account, u.role_id,
		       r.id, r.name
		FROM users u
		LEFT JOIN roles r ON u.role_id = r.id
		WHERE u.id = $1
	`, id).Scan(
		&u.ID, &name, &school, &leaderTitle, &u.Account, &u.Password, &bankAccount, &roleID,
		&rID, &roleName,
	)
	if err != nil {
		return nil, err
	}

	u.Name = name.String
	u.School = school.String
	u.LeaderTitle = leaderTitle.String
	u.BankAccount = bankAccount.String

	if roleID.Valid {
		u.RoleID = int(roleID.Int64)
	}
	if rID.Valid {
		u.Role = models.Role{
			ID:   int(rID.Int64),
			Name: roleName.String,
		}
	}

	return &u, nil
}

func (r *UserRepository) GetByAccount(account string) (*models.User, error) {
	var u models.User
	var roleID, rID sql.NullInt64
	var roleName sql.NullString
	var name, school, leaderTitle, bankAccount sql.NullString

	err := r.db.QueryRow(`
		SELECT u.id, u.name, u.school, u.leader_title, u.account, u.password, u.bank_account, u.role_id,
		       r.id, r.name
		FROM users u
		LEFT JOIN roles r ON u.role_id = r.id
		WHERE u.account = $1
	`, account).Scan(
		&u.ID, &name, &school, &leaderTitle, &u.Account, &u.Password, &bankAccount, &roleID,
		&rID, &roleName,
	)
	if err != nil {
		return nil, err
	}

	u.Name = name.String
	u.School = school.String
	u.LeaderTitle = leaderTitle.String
	u.BankAccount = bankAccount.String

	if roleID.Valid {
		u.RoleID = int(roleID.Int64)
	}
	if rID.Valid {
		u.Role = models.Role{
			ID:   int(rID.Int64),
			Name: roleName.String,
		}
	}

	return &u, nil
}

func (r *UserRepository) Update(user *models.User) error {
	_, err := r.db.Exec(`
		UPDATE users 
		SET name = $1, school = $2, leader_title = $3, account = $4, password = $5, bank_account = $6, role_id = $7
		WHERE id = $8
	`, user.Name, user.School, user.LeaderTitle, user.Account, user.Password, user.BankAccount, user.RoleID, user.ID)
	return err
}

func (r *UserRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM users WHERE id = $1`, id)
	return err
}
