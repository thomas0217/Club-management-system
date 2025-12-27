package middlewares

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RBACMiddleware(db *sql.DB, target string, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleID, exists := c.Get("roleID")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Role not found in context"})
			c.Abort()
			return
		}

		// Check if the role has the required permission
		var count int
		err := db.QueryRow(`
			SELECT COUNT(*) FROM permission_roles pr
			JOIN permissions p ON p.id = pr.permission_id
			WHERE pr.role_id = $1 AND p.target = $2 AND p.action = $3
		`, roleID, target, action).Scan(&count)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error checking permissions"})
			c.Abort()
			return
		}

		if count == 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
			c.Abort()
			return
		}

		c.Next()
	}
}
