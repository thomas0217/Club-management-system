package controllers

import (
	"mcsys/internal/models"
	"mcsys/internal/repositories"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ReimbursementController struct {
	repo *repositories.ReimbursementRepository
}

func NewReimbursementController(repo *repositories.ReimbursementRepository) *ReimbursementController {
	return &ReimbursementController{repo: repo}
}

func (ctrl *ReimbursementController) Create(c *gin.Context) {
	var reimbursement models.Reimbursement
	if err := c.ShouldBindJSON(&reimbursement); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.repo.Create(&reimbursement); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, reimbursement)
}

func (ctrl *ReimbursementController) GetAll(c *gin.Context) {
	reimbursements, err := ctrl.repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reimbursements)
}

func (ctrl *ReimbursementController) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	reimbursement, err := ctrl.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reimbursement not found"})
		return
	}

	c.JSON(http.StatusOK, reimbursement)
}

func (ctrl *ReimbursementController) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var reimbursement models.Reimbursement
	if err := c.ShouldBindJSON(&reimbursement); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	reimbursement.ID = id

	if err := ctrl.repo.Update(&reimbursement); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reimbursement)
}

func (ctrl *ReimbursementController) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := ctrl.repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reimbursement deleted"})
}
