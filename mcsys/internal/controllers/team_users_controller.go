package controllers

import (
	"mcsys/internal/models"
	"mcsys/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TeamUserController struct {
	service *services.TeamUserService
}

func NewTeamUserController(service *services.TeamUserService) *TeamUserController {
	return &TeamUserController{service: service}
}

func (ctrl *TeamUserController) Create(c *gin.Context) {
	var teamUser models.TeamUser
	if err := c.ShouldBindJSON(&teamUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.service.Create(&teamUser); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, teamUser)
}

func (ctrl *TeamUserController) GetAll(c *gin.Context) {
	teamUsers, err := ctrl.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, teamUsers)
}

func (ctrl *TeamUserController) GetByID(c *gin.Context) {
	teamID, err := strconv.Atoi(c.Param("team_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Team ID"})
		return
	}
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid User ID"})
		return
	}

	teamUser, err := ctrl.service.GetByID(teamID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "TeamUser not found"})
		return
	}

	c.JSON(http.StatusOK, teamUser)
}

func (ctrl *TeamUserController) Update(c *gin.Context) {
	teamID, err := strconv.Atoi(c.Param("team_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Team ID"})
		return
	}
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid User ID"})
		return
	}

	var teamUser models.TeamUser
	if err := c.ShouldBindJSON(&teamUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	teamUser.TeamID = teamID
	teamUser.UserID = userID

	if err := ctrl.service.Update(&teamUser); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, teamUser)
}

func (ctrl *TeamUserController) Delete(c *gin.Context) {
	teamID, err := strconv.Atoi(c.Param("team_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Team ID"})
		return
	}
	userID, err := strconv.Atoi(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid User ID"})
		return
	}

	if err := ctrl.service.Delete(teamID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "TeamUser deleted"})
}
