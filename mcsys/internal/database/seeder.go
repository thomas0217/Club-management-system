package database

import (
	"log"
	"mcsys/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB, adminAccount, adminPassword string) {
	// Define Roles
	roles := []models.Role{
		{Name: "Admin"},
		{Name: "Superuser"},
		{Name: "Member"},
		{Name: "Forbidden"},
	}

	for _, r := range roles {
		if err := db.FirstOrCreate(&models.Role{}, models.Role{Name: r.Name}).Error; err != nil {
			log.Printf("Failed to seed role %s: %v", r.Name, err)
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
			perm := models.Permission{
				Target:      res,
				Action:      act,
				Description: act + " " + res,
			}
			if err := db.Where(models.Permission{Target: res, Action: act}).FirstOrCreate(&perm).Error; err != nil {
				log.Printf("Failed to seed permission %s %s: %v", act, res, err)
			}
		}
	}

	// All permissions
	assignPermissions(db, "Admin", resources, actions)

	// Superuser: CRUD on Reimbursements, Events. Read others.
	assignPermissions(db, "Superuser", []string{"reimbursements", "events", "teams", "receipts"}, actions)
	assignPermissions(db, "Superuser", []string{"users", "roles", "permissions", "transactions"}, []string{"read"})

	//  Member: can create/read/update/delete reimbursements (but app logic may still restrict to "own")
	assignPermissions(db, "Member", []string{"reimbursements"}, []string{"create", "read", "update", "delete"})

	//  Member: can read basic resources
	MemberReadResources := []string{"users", "roles", "permissions", "teams", "events"}
	assignPermissions(db, "Member", MemberReadResources, []string{"read"})

	// ✅ Member: can create/read/update/delete reimbursements (but later controller will restrict to "own")
	assignPermissions(db, "Member", []string{"reimbursements"}, []string{"create", "read", "update", "delete"})

	// Forbidden: None

	createDefaultAdmin(db, adminAccount, adminPassword)
}

func createDefaultAdmin(db *gorm.DB, account, password string) {
	var adminRole models.Role
	if err := db.Where("name = ?", "Admin").First(&adminRole).Error; err != nil {
		log.Printf("Admin role not found")
		return
	}

	var user models.User
	if err := db.Where("account = ?", account).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			admin := models.User{
				Name:     "Administrator",
				Account:  account,
				Password: string(hashedPassword),
				RoleID:   adminRole.ID,
			}
			db.Create(&admin)
			log.Printf("Default admin user created: account=%s", account)
		}
	}
}

func assignPermissions(db *gorm.DB, roleName string, targets []string, actions []string) {
	var role models.Role
	if err := db.Where("name = ?", roleName).First(&role).Error; err != nil {
		log.Printf("Role %s not found", roleName)
		return
	}

	for _, target := range targets {
		for _, action := range actions {
			var perm models.Permission
			if err := db.Where("target = ? AND action = ?", target, action).First(&perm).Error; err != nil {
				continue
			}

			var pr models.PermissionRole
			if err := db.Where("role_id = ? AND permission_id = ?", role.ID, perm.ID).First(&pr).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					db.Create(&models.PermissionRole{
						RoleID:       role.ID,
						PermissionID: perm.ID,
					})
				}
			}
		}
	}
}
