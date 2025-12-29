package router

import (
	"database/sql"
	"mcsys/internal/config"
	"mcsys/internal/controllers"
	"mcsys/internal/middlewares"
	"mcsys/internal/repositories"
	"mcsys/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *sql.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// Middleware
	r.Use(middlewares.CORSMiddleware())

	// Repositories
	userRepo := repositories.NewUserRepository(db)
	roleRepo := repositories.NewRoleRepository(db)
	permissionRepo := repositories.NewPermissionRepository(db)
	permissionRoleRepo := repositories.NewPermissionRoleRepository(db)
	teamRepo := repositories.NewTeamRepository(db)
	teamUserRepo := repositories.NewTeamUserRepository(db)
	eventRepo := repositories.NewEventRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)
	reimbursementRepo := repositories.NewReimbursementRepository(db)
	receiptRepo := repositories.NewReceiptRepository(db)

	// Services
	userService := services.NewUserService(userRepo, cfg.JWTSecret)
	roleService := services.NewRoleService(roleRepo)
	permissionService := services.NewPermissionService(permissionRepo)
	permissionRoleService := services.NewPermissionRoleService(permissionRoleRepo)
	teamService := services.NewTeamService(teamRepo)
	teamUserService := services.NewTeamUserService(teamUserRepo, reimbursementRepo)
	eventService := services.NewEventService(eventRepo)
	transactionService := services.NewTransactionService(transactionRepo)
	reimbursementService := services.NewReimbursementService(reimbursementRepo, cfg)
	receiptService := services.NewReceiptService(receiptRepo)

	// Controllers
	userCtrl := controllers.NewUserController(userService)
	roleCtrl := controllers.NewRoleController(roleService)
	permissionCtrl := controllers.NewPermissionController(permissionService)
	permissionRoleCtrl := controllers.NewPermissionRoleController(permissionRoleService)
	teamCtrl := controllers.NewTeamController(teamService)
	teamUserCtrl := controllers.NewTeamUserController(teamUserService)
	eventCtrl := controllers.NewEventController(eventService)
	transactionCtrl := controllers.NewTransactionController(transactionService)
	reimbursementCtrl := controllers.NewReimbursementController(reimbursementService, teamUserService)
	receiptCtrl := controllers.NewReceiptController(receiptService, cfg)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Static file serving for uploaded receipts
	r.Static("/uploads", "./uploads")

	// Public Routes
	r.POST("/api/v1/login", userCtrl.Login)
	r.GET("/api/v1/reimbursement-types-config", func(c *gin.Context) {
		c.JSON(200, gin.H{"types": cfg.ReimTypes})
	})

	api := r.Group("/api/v1")
	api.Use(middlewares.AuthMiddleware(cfg.JWTSecret))
	{
		// Self-service profile update (no RBAC; any authenticated user)
		api.PUT("/profile", userCtrl.UpdateProfile)

		// Users
		api.POST("/users", middlewares.RBACMiddleware(db, "users", "create"), userCtrl.Create)
		api.GET("/users", middlewares.RBACMiddleware(db, "users", "read"), userCtrl.GetAll)
		api.GET("/users/:id", middlewares.RBACMiddleware(db, "users", "read"), userCtrl.GetByID)
		api.PUT("/users/:id", middlewares.RBACMiddleware(db, "users", "update"), userCtrl.Update)
		api.DELETE("/users/:id", middlewares.RBACMiddleware(db, "users", "delete"), userCtrl.Delete)

		// Roles
		api.POST("/roles", middlewares.RBACMiddleware(db, "roles", "create"), roleCtrl.Create)
		api.GET("/roles", middlewares.RBACMiddleware(db, "roles", "read"), roleCtrl.GetAll)
		api.GET("/roles/:id", middlewares.RBACMiddleware(db, "roles", "read"), roleCtrl.GetByID)
		api.PUT("/roles/:id", middlewares.RBACMiddleware(db, "roles", "update"), roleCtrl.Update)
		api.DELETE("/roles/:id", middlewares.RBACMiddleware(db, "roles", "delete"), roleCtrl.Delete)

		// Permissions
		api.POST("/permissions", middlewares.RBACMiddleware(db, "permissions", "create"), permissionCtrl.Create)
		api.GET("/permissions", middlewares.RBACMiddleware(db, "permissions", "read"), permissionCtrl.GetAll)
		api.GET("/permissions/:id", middlewares.RBACMiddleware(db, "permissions", "read"), permissionCtrl.GetByID)
		api.PUT("/permissions/:id", middlewares.RBACMiddleware(db, "permissions", "update"), permissionCtrl.Update)
		api.DELETE("/permissions/:id", middlewares.RBACMiddleware(db, "permissions", "delete"), permissionCtrl.Delete)

		// Permission Roles
		api.POST("/permission-roles", middlewares.RBACMiddleware(db, "permission_roles", "create"), permissionRoleCtrl.Create)
		api.GET("/permission-roles", middlewares.RBACMiddleware(db, "permission_roles", "read"), permissionRoleCtrl.GetAll)
		api.GET("/permission-roles/:role_id/:permission_id", middlewares.RBACMiddleware(db, "permission_roles", "read"), permissionRoleCtrl.GetByID)
		api.PUT("/permission-roles/:role_id/:permission_id", middlewares.RBACMiddleware(db, "permission_roles", "update"), permissionRoleCtrl.Update)
		api.DELETE("/permission-roles/:role_id/:permission_id", middlewares.RBACMiddleware(db, "permission_roles", "delete"), permissionRoleCtrl.Delete)

		// Teams
		api.POST("/teams", middlewares.RBACMiddleware(db, "teams", "create"), teamCtrl.Create)
		api.GET("/teams", middlewares.RBACMiddleware(db, "teams", "read"), teamCtrl.GetAll)
		api.GET("/teams/:id", middlewares.RBACMiddleware(db, "teams", "read"), teamCtrl.GetByID)
		api.GET("/teams/:id/budget-status", middlewares.RBACMiddleware(db, "teams", "read"), teamCtrl.GetBudgetStatus)
		api.PUT("/teams/:id", middlewares.RBACMiddleware(db, "teams", "update"), teamCtrl.Update)
		api.DELETE("/teams/:id", middlewares.RBACMiddleware(db, "teams", "delete"), teamCtrl.Delete)

		// Team Users
		api.POST("/team-users", middlewares.RBACMiddleware(db, "team_users", "create"), teamUserCtrl.Create)
		api.GET("/team-users", middlewares.RBACMiddleware(db, "team_users", "read"), teamUserCtrl.GetAll)
		api.GET("/team-users/:team_id/:user_id", middlewares.RBACMiddleware(db, "team_users", "read"), teamUserCtrl.GetByID)
		api.GET("/team-users/:team_id/:user_id/can-remove", middlewares.RBACMiddleware(db, "team_users", "read"), teamUserCtrl.CheckCanRemove)
		api.PUT("/team-users/:team_id/:user_id", middlewares.RBACMiddleware(db, "team_users", "update"), teamUserCtrl.Update)
		api.DELETE("/team-users/:team_id/:user_id", middlewares.RBACMiddleware(db, "team_users", "delete"), teamUserCtrl.Delete)

		// Events
		api.POST("/events", middlewares.RBACMiddleware(db, "events", "create"), eventCtrl.Create)
		api.GET("/events", middlewares.RBACMiddleware(db, "events", "read"), eventCtrl.GetAll)
		api.GET("/events/:id", middlewares.RBACMiddleware(db, "events", "read"), eventCtrl.GetByID)
		api.PUT("/events/:id", middlewares.RBACMiddleware(db, "events", "update"), eventCtrl.Update)
		api.DELETE("/events/:id", middlewares.RBACMiddleware(db, "events", "delete"), eventCtrl.Delete)

		// Transactions
		api.POST("/transactions", middlewares.RBACMiddleware(db, "transactions", "create"), transactionCtrl.Create)
		api.GET("/transactions", middlewares.RBACMiddleware(db, "transactions", "read"), transactionCtrl.GetAll)
		api.GET("/transactions/:id", middlewares.RBACMiddleware(db, "transactions", "read"), transactionCtrl.GetByID)
		api.PUT("/transactions/:id", middlewares.RBACMiddleware(db, "transactions", "update"), transactionCtrl.Update)
		api.DELETE("/transactions/:id", middlewares.RBACMiddleware(db, "transactions", "delete"), transactionCtrl.Delete)

		// Reimbursements
		api.POST("/reimbursements", middlewares.RBACMiddleware(db, "reimbursements", "create"), reimbursementCtrl.Create)
		api.GET("/reimbursements", middlewares.RBACMiddleware(db, "reimbursements", "read"), reimbursementCtrl.GetAll)
		api.GET("/reimbursements/pending", middlewares.RBACMiddleware(db, "reimbursements", "read"), reimbursementCtrl.GetPending)
		api.GET("/reimbursements/my-teams", middlewares.RBACMiddleware(db, "reimbursements", "read"), reimbursementCtrl.GetMyTeams)
		api.GET("/reimbursements/:id", middlewares.RBACMiddleware(db, "reimbursements", "read"), reimbursementCtrl.GetByID)
		api.PUT("/reimbursements/:id", middlewares.RBACMiddleware(db, "reimbursements", "update"), reimbursementCtrl.Update)
		api.POST("/reimbursements/:id/approve", middlewares.RBACMiddleware(db, "reimbursements", "update"), reimbursementCtrl.Approve)
		api.DELETE("/reimbursements/:id", middlewares.RBACMiddleware(db, "reimbursements", "delete"), reimbursementCtrl.Delete)
		api.POST("/reimbursements/:id/archive", middlewares.RBACMiddleware(db, "reimbursements", "update"), reimbursementCtrl.Archive)
		api.POST("/reimbursements/:id/unarchive", middlewares.RBACMiddleware(db, "reimbursements", "update"), reimbursementCtrl.Unarchive)

		// Receipts
		api.POST("/receipts", middlewares.RBACMiddleware(db, "receipts", "create"), receiptCtrl.Create)
		api.POST("/receipts/upload", middlewares.RBACMiddleware(db, "receipts", "create"), receiptCtrl.Upload)
		api.GET("/receipts", middlewares.RBACMiddleware(db, "receipts", "read"), receiptCtrl.GetAll)
		api.GET("/receipts/by-reimbursement/:reim_id", middlewares.RBACMiddleware(db, "receipts", "read"), receiptCtrl.GetByReimbursement)
		api.GET("/receipts/:id", middlewares.RBACMiddleware(db, "receipts", "read"), receiptCtrl.GetByID)
		api.PUT("/receipts/:id", middlewares.RBACMiddleware(db, "receipts", "update"), receiptCtrl.Update)
		api.DELETE("/receipts/:id", middlewares.RBACMiddleware(db, "receipts", "delete"), receiptCtrl.Delete)

		// Receipt file upload (on reimbursements)
		api.POST("/reimbursements/:id/receipts", middlewares.RBACMiddleware(db, "receipts", "create"), reimbursementCtrl.UploadReceipt)
		api.DELETE("/reimbursements/:id/receipts/:receipt_id", middlewares.RBACMiddleware(db, "receipts", "delete"), reimbursementCtrl.DeleteReceipt)
	}

	// Static file serving for uploaded receipts
	r.Static("/uploads", "./uploads")

	return r
}
