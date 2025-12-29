package controllers

import (
	"fmt"
	"mcsys/internal/config"
	"mcsys/internal/models"
	"mcsys/internal/services"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ReceiptController struct {
	service *services.ReceiptService
	cfg     *config.Config
}

func NewReceiptController(service *services.ReceiptService, cfg *config.Config) *ReceiptController {
	return &ReceiptController{service: service, cfg: cfg}
}

// Upload handles file upload for receipts
func (ctrl *ReceiptController) Upload(c *gin.Context) {
	// Get reim_id from form
	reimIDStr := c.PostForm("reim_id")
	if reimIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reim_id is required"})
		return
	}
	reimID, err := strconv.Atoi(reimIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reim_id"})
		return
	}

	// Get file from form
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}

	// Validate file size (MaxFileSizeMB in MB)
	maxSize := ctrl.cfg.MaxFileSizeMB * 1024 * 1024
	if file.Size > maxSize {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("File size exceeds limit of %dMB", ctrl.cfg.MaxFileSizeMB),
		})
		return
	}

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".pdf": true}
	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid file type. Allowed: jpg, jpeg, png, pdf",
		})
		return
	}

	// Create upload directory if not exists
	if err := os.MkdirAll(ctrl.cfg.UploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	// Generate unique filename
	uniqueID := uuid.New().String()
	filename := fmt.Sprintf("%d_%s%s", reimID, uniqueID, ext)
	filePath := filepath.Join(ctrl.cfg.UploadDir, filename)

	// Save file to disk
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Create receipt record
	// Path should be relative to serve via static files
	relativePath := "/uploads/receipts/" + filename
	receipt := &models.Receipt{
		Path:     relativePath,
		Uploaded: time.Now(),
		ReimID:   reimID,
	}

	if err := ctrl.service.Create(receipt); err != nil {
		// Clean up file if DB insert fails
		os.Remove(filePath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save receipt record"})
		return
	}

	c.JSON(http.StatusCreated, receipt)
}

// GetByReimbursement returns all receipts for a given reimbursement
func (ctrl *ReceiptController) GetByReimbursement(c *gin.Context) {
	reimID, err := strconv.Atoi(c.Param("reim_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reimbursement ID"})
		return
	}

	receipts, err := ctrl.service.GetByReimbursementID(reimID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch receipts"})
		return
	}

	c.JSON(http.StatusOK, receipts)
}

func (ctrl *ReceiptController) Create(c *gin.Context) {
	var receipt models.Receipt
	if err := c.ShouldBindJSON(&receipt); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.service.Create(&receipt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, receipt)
}

func (ctrl *ReceiptController) GetAll(c *gin.Context) {
	receipts, err := ctrl.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, receipts)
}

func (ctrl *ReceiptController) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	receipt, err := ctrl.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Receipt not found"})
		return
	}

	c.JSON(http.StatusOK, receipt)
}

func (ctrl *ReceiptController) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var receipt models.Receipt
	if err := c.ShouldBindJSON(&receipt); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	receipt.ID = id

	if err := ctrl.service.Update(&receipt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, receipt)
}

func (ctrl *ReceiptController) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := ctrl.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Receipt deleted"})
}
