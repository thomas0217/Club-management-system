package controllers

import (
	"mcsys/internal/models"
	"mcsys/internal/repositories"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TeamUserController struct {
	repo *repositories.TeamUserRepository
}

func NewTeamUserController(repo *repositories.TeamUserRepository) *TeamUserController {
	return &TeamUserController{repo: repo}
}

func (ctrl *TeamUserController) Create(c *gin.Context) {
	var teamUser models.TeamUser
	if err := c.ShouldBindJSON(&teamUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.repo.Create(&teamUser); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, teamUser)
}

func (ctrl *TeamUserController) GetAll(c *gin.Context) {
	teamUsers, err := ctrl.repo.GetAll()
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

	teamUser, err := ctrl.repo.GetByID(teamID, userID)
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

	if err := ctrl.repo.Update(&teamUser); err != nil {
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

	if err := ctrl.repo.Delete(teamID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "TeamUser deleted"})
}
