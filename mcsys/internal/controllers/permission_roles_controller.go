package controllers

import (
	"mcsys/internal/models"
	"mcsys/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PermissionRoleController struct {
	service *services.PermissionRoleService
}

func NewPermissionRoleController(service *services.PermissionRoleService) *PermissionRoleController {
	return &PermissionRoleController{service: service}
}

func (ctrl *PermissionRoleController) Create(c *gin.Context) {
	var permissionRole models.PermissionRole
	if err := c.ShouldBindJSON(&permissionRole); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.service.Create(&permissionRole); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, permissionRole)
}

func (ctrl *PermissionRoleController) GetAll(c *gin.Context) {
	permissionRoles, err := ctrl.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, permissionRoles)
}

func (ctrl *PermissionRoleController) GetByID(c *gin.Context) {
	roleID, err := strconv.Atoi(c.Param("role_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Role ID"})
		return
	}
	permissionID, err := strconv.Atoi(c.Param("permission_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Permission ID"})
		return
	}

	permissionRole, err := ctrl.service.GetByID(roleID, permissionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "PermissionRole not found"})
		return
	}

	c.JSON(http.StatusOK, permissionRole)
}

func (ctrl *PermissionRoleController) Update(c *gin.Context) {
	roleID, err := strconv.Atoi(c.Param("role_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Role ID"})
		return
	}
	permissionID, err := strconv.Atoi(c.Param("permission_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Permission ID"})
		return
	}

	var permissionRole models.PermissionRole
	if err := c.ShouldBindJSON(&permissionRole); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	permissionRole.RoleID = roleID
	permissionRole.PermissionID = permissionID

	if err := ctrl.service.Update(&permissionRole); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, permissionRole)
}

func (ctrl *PermissionRoleController) Delete(c *gin.Context) {
	roleID, err := strconv.Atoi(c.Param("role_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Role ID"})
		return
	}
	permissionID, err := strconv.Atoi(c.Param("permission_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Permission ID"})
		return
	}

	if err := ctrl.service.Delete(roleID, permissionID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "PermissionRole deleted"})
}
