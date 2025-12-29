package database

import (
	"database/sql"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func Seed(db *sql.DB, adminAccount, adminPassword string) {
	// Define Roles
	roles := []string{"Admin", "Superuser", "Member", "Forbidden"}

	for _, roleName := range roles {
		_, err := db.Exec(`INSERT INTO roles (name) VALUES ($1) ON CONFLICT (name) DO NOTHING`, roleName)
		if err != nil {
			log.Printf("Failed to seed role %s: %v", roleName, err)
		}
	}

	// Define Resources and Actions
	resources := []string{
		"users", "roles", "permissions", "permission_roles",
		"teams", "team_users", "events", "transactions",
		"reimbursements", "receipts",
	}
	actions := []string{"create", "read", "update", "delete"}

	// Create Permissions
	for _, res := range resources {
		for _, act := range actions {
			description := act + " " + res
			_, err := db.Exec(`
				INSERT INTO permissions (target, action, description) 
				VALUES ($1, $2, $3) 
				ON CONFLICT (target, action) DO NOTHING
			`, res, act, description)
			if err != nil {
				log.Printf("Failed to seed permission %s %s: %v", act, res, err)
			}
		}
	}

	// Admin: All permissions
	assignPermissions(db, "Admin", resources, actions)

	// Superuser: CRUD on Reimbursements, Events. Read others.
	assignPermissions(db, "Superuser", []string{"reimbursements", "events", "teams", "receipts"}, actions)
	assignPermissions(db, "Superuser", []string{"users", "roles", "permissions", "transactions"}, []string{"read"})

	// Member: can create/read/update/delete reimbursements (but app logic may still restrict to "own")
	assignPermissions(db, "Member", []string{"reimbursements"}, []string{"create", "read", "update", "delete"})

	// Member: can read basic resources
	memberReadResources := []string{"users", "roles", "permissions", "teams", "events"}
	assignPermissions(db, "Member", memberReadResources, []string{"read"})

	// Forbidden: None

	createDefaultAdmin(db, adminAccount, adminPassword)
}

func createDefaultAdmin(db *sql.DB, account, password string) {
	// Get Admin role ID
	var adminRoleID int
	err := db.QueryRow(`SELECT id FROM roles WHERE name = $1`, "Admin").Scan(&adminRoleID)
	if err != nil {
		log.Printf("Admin role not found: %v", err)
		return
	}

	// Check if admin user exists
	var exists bool
	err = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE account = $1)`, account).Scan(&exists)
	if err != nil {
		log.Printf("Error checking admin user: %v", err)
		return
	}

	if !exists {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		_, err := db.Exec(`
			INSERT INTO users (name, account, password, role_id) 
			VALUES ($1, $2, $3, $4)
		`, "Administrator", account, string(hashedPassword), adminRoleID)
		if err != nil {
			log.Printf("Failed to create admin user: %v", err)
			return
		}
		log.Printf("Default admin user created: account=%s", account)
	}
}

func assignPermissions(db *sql.DB, roleName string, targets []string, actions []string) {
	// Get Role ID
	var roleID int
	err := db.QueryRow(`SELECT id FROM roles WHERE name = $1`, roleName).Scan(&roleID)
	if err != nil {
		log.Printf("Role %s not found: %v", roleName, err)
		return
	}

	for _, target := range targets {
		for _, action := range actions {
			// Get Permission ID
			var permID int
			err := db.QueryRow(`SELECT id FROM permissions WHERE target = $1 AND action = $2`, target, action).Scan(&permID)
			if err != nil {
				continue
			}

			// Insert permission role if not exists
			_, err = db.Exec(`
				INSERT INTO permission_roles (role_id, permission_id) 
				VALUES ($1, $2) 
				ON CONFLICT (role_id, permission_id) DO NOTHING
			`, roleID, permID)
			if err != nil {
				log.Printf("Failed to assign permission %s %s to role %s: %v", action, target, roleName, err)
			}
		}
	}
}
