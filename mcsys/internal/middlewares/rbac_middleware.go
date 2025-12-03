package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RBACMiddleware(db *gorm.DB, target string, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleID, exists := c.Get("roleID")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Role not found in context"})
			c.Abort()
			return
		}

		// Check if the role has the required permission
		var count int64
		err := db.Table("permission_roles").
			Joins("JOIN permissions ON permissions.id = permission_roles.permission_id").
			Where("permission_roles.role_id = ? AND permissions.target = ? AND permissions.action = ?", roleID, target, action).
			Count(&count).Error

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
