package router

import (
	"mcsys/internal/config"
	"mcsys/internal/controllers"
	"mcsys/internal/middlewares"
	"mcsys/internal/repositories"
	"mcsys/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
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
	teamUserService := services.NewTeamUserService(teamUserRepo)
	eventService := services.NewEventService(eventRepo)
	transactionService := services.NewTransactionService(transactionRepo)
	reimbursementService := services.NewReimbursementService(reimbursementRepo)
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
	reimbursementCtrl := controllers.NewReimbursementController(reimbursementService)
	receiptCtrl := controllers.NewReceiptController(receiptService)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Public Routes
	r.POST("/api/v1/login", userCtrl.Login)

	api := r.Group("/api/v1")
	api.Use(middlewares.AuthMiddleware(cfg.JWTSecret))
	{
		// Users
		api.POST("/users", userCtrl.Create)
		api.GET("/users", userCtrl.GetAll)
		api.GET("/users/:id", userCtrl.GetByID)
		api.PUT("/users/:id", userCtrl.Update)
		api.DELETE("/users/:id", userCtrl.Delete)

		// Roles
		api.POST("/roles", roleCtrl.Create)
		api.GET("/roles", roleCtrl.GetAll)
		api.GET("/roles/:id", roleCtrl.GetByID)
		api.PUT("/roles/:id", roleCtrl.Update)
		api.DELETE("/roles/:id", roleCtrl.Delete)

		// Permissions
		api.POST("/permissions", permissionCtrl.Create)
		api.GET("/permissions", permissionCtrl.GetAll)
		api.GET("/permissions/:id", permissionCtrl.GetByID)
		api.PUT("/permissions/:id", permissionCtrl.Update)
		api.DELETE("/permissions/:id", permissionCtrl.Delete)

		// Permission Roles
		api.POST("/permission-roles", permissionRoleCtrl.Create)
		api.GET("/permission-roles", permissionRoleCtrl.GetAll)
		api.GET("/permission-roles/:role_id/:permission_id", permissionRoleCtrl.GetByID)
		api.PUT("/permission-roles/:role_id/:permission_id", permissionRoleCtrl.Update)
		api.DELETE("/permission-roles/:role_id/:permission_id", permissionRoleCtrl.Delete)

		// Teams
		api.POST("/teams", teamCtrl.Create)
		api.GET("/teams", teamCtrl.GetAll)
		api.GET("/teams/:id", teamCtrl.GetByID)
		api.PUT("/teams/:id", teamCtrl.Update)
		api.DELETE("/teams/:id", teamCtrl.Delete)

		// Team Users
		api.POST("/team-users", teamUserCtrl.Create)
		api.GET("/team-users", teamUserCtrl.GetAll)
		api.GET("/team-users/:team_id/:user_id", teamUserCtrl.GetByID)
		api.PUT("/team-users/:team_id/:user_id", teamUserCtrl.Update)
		api.DELETE("/team-users/:team_id/:user_id", teamUserCtrl.Delete)

		// Events
		api.POST("/events", eventCtrl.Create)
		api.GET("/events", eventCtrl.GetAll)
		api.GET("/events/:id", eventCtrl.GetByID)
		api.PUT("/events/:id", eventCtrl.Update)
		api.DELETE("/events/:id", eventCtrl.Delete)

		// Transactions
		api.POST("/transactions", transactionCtrl.Create)
		api.GET("/transactions", transactionCtrl.GetAll)
		api.GET("/transactions/:id", transactionCtrl.GetByID)
		api.PUT("/transactions/:id", transactionCtrl.Update)
		api.DELETE("/transactions/:id", transactionCtrl.Delete)

		// Reimbursements
		api.POST("/reimbursements", reimbursementCtrl.Create)
		api.GET("/reimbursements", reimbursementCtrl.GetAll)
		api.GET("/reimbursements/:id", reimbursementCtrl.GetByID)
		api.PUT("/reimbursements/:id", reimbursementCtrl.Update)
		api.DELETE("/reimbursements/:id", reimbursementCtrl.Delete)

		// Receipts
		api.POST("/receipts", receiptCtrl.Create)
		api.GET("/receipts", receiptCtrl.GetAll)
		api.GET("/receipts/:id", receiptCtrl.GetByID)
		api.PUT("/receipts/:id", receiptCtrl.Update)
		api.DELETE("/receipts/:id", receiptCtrl.Delete)
	}

	return r
}
