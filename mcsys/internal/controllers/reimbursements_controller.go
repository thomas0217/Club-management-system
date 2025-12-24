package controllers

import (
	"mcsys/internal/models"
	"mcsys/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ReimbursementController struct {
	service *services.ReimbursementService
}

func NewReimbursementController(service *services.ReimbursementService) *ReimbursementController {
	return &ReimbursementController{service: service}
}

func (ctrl *ReimbursementController) Create(c *gin.Context) {
	var reimbursement models.Reimbursement
	if err := c.ShouldBindJSON(&reimbursement); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.service.Create(&reimbursement); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, reimbursement)
}

/*
	func (ctrl *ReimbursementController) GetAll(c *gin.Context) {
		reimbursements, err := ctrl.service.GetAll()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, reimbursements)
	}
*/
func (ctrl *ReimbursementController) GetAll(c *gin.Context) {
	includeArchived, err := strconv.ParseBool(c.Query("includeArchived"))
	if err != nil {
		includeArchived = false
	}

	reimbursements, err := ctrl.service.GetAll(includeArchived)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reimbursements)
}

func (ctrl *ReimbursementController) GetPending(c *gin.Context) {
	reimbursements, err := ctrl.service.GetPending()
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

	reimbursement, err := ctrl.service.GetByID(id)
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

	if err := ctrl.service.Update(&reimbursement); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reimbursement)
}

type ApproveReimbursementRequest struct {
	Force bool `json:"force"`
}

func (ctrl *ReimbursementController) Approve(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var req ApproveReimbursementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reimbursement, err := ctrl.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reimbursement not found"})
		return
	}

	// TODO: insert budget check logic here and return warning info
	reimbursement.Status = "Approved"
	if err := ctrl.service.Update(reimbursement); err != nil {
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

	if err := ctrl.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reimbursement deleted"})
}

func (ctrl *ReimbursementController) Archive(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := ctrl.service.ArchiveByID(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "archived"})
}

func (ctrl *ReimbursementController) Unarchive(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := ctrl.service.UnarchiveByID(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "unarchived"})
}
