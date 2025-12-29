package controllers

import (
	"fmt"
	"mcsys/internal/models"
	"mcsys/internal/services"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type ReimbursementController struct {
	service         *services.ReimbursementService
	teamUserService *services.TeamUserService
	receiptService  *services.ReceiptService
}

func NewReimbursementController(service *services.ReimbursementService, teamUserService *services.TeamUserService, receiptService *services.ReceiptService) *ReimbursementController {
	return &ReimbursementController{service: service, teamUserService: teamUserService, receiptService: receiptService}
}

func (ctrl *ReimbursementController) Create(c *gin.Context) {
	var reimbursement models.Reimbursement

	if err := c.ShouldBindJSON(&reimbursement); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ✅ 強制使用 token 的 user id，避免前端亂塞 adder_id
	uid := mustUserID(c)
	reimbursement.AdderID = int(uid)
	reimbursement.IsArchived = false

	// ✅ Real-time membership validation to prevent ghost reimbursements
	if reimbursement.TeamID != nil && *reimbursement.TeamID != 0 {
		isMember, err := ctrl.teamUserService.IsUserInTeam(*reimbursement.TeamID, int(uid))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate team membership"})
			return
		}
		if !isMember {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"error":   "MEMBERSHIP_INVALID",
				"message": "You are no longer a member of this team. Please refresh your page.",
			})
			return
		}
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
*/

func (ctrl *ReimbursementController) GetAll(c *gin.Context) {
	includeArchived, _ := strconv.ParseBool(c.Query("includeArchived"))

	if isMember(c) {
		uid := mustUserID(c)
		reimbursements, err := ctrl.service.GetAllByAdder(uid, includeArchived)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, reimbursements)
		return
	}

	reimbursements, err := ctrl.service.GetAll(includeArchived)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, reimbursements)
}

/*
	func (ctrl *ReimbursementController) GetPending(c *gin.Context) {
		reimbursements, err := ctrl.service.GetPending()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, reimbursements)
	}
*/

func (ctrl *ReimbursementController) GetPending(c *gin.Context) {

	if isMember(c) {
		uid := mustUserID(c)
		reimbursements, err := ctrl.service.GetPendingByAdder(uid)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, reimbursements)
		return
	}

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

	// ✅ 先拿舊資料（保留 AdderID / CreatedAt）
	existing, err := ctrl.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reimbursement not found"})
		return
	}

	// ✅ 只 bind「允許被改的欄位」
	var input struct {
		Content  string  `json:"content"`
		Amount   float64 `json:"amount"`
		Status   string  `json:"status"`
		ReimType string  `json:"reim_type"`
		Purpose  string  `json:"purpose"`
		TeamID   *int    `json:"team_id"`
		EventID  *int    `json:"event_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ✅ 把可改欄位寫回 existing（AdderID 不動）
	existing.Content = input.Content
	existing.Amount = input.Amount
	existing.Status = input.Status
	existing.ReimType = input.ReimType
	existing.Purpose = input.Purpose
	existing.TeamID = input.TeamID
	existing.EventID = input.EventID

	// ✅ optional：避免 gorm 想動關聯（安全）
	existing.Adder = models.User{}
	existing.Team = models.Team{}
	existing.Event = models.Event{}

	if err := ctrl.service.Update(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, existing)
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

// GetMyTeams returns events and teams the current user belongs to
func (ctrl *ReimbursementController) GetMyTeams(c *gin.Context) {
	uid := mustUserID(c)

	teamUsers, err := ctrl.teamUserService.GetTeamsByUserID(int(uid))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user teams"})
		return
	}

	c.JSON(http.StatusOK, teamUsers)
}

// UploadReceipt handles file upload for reimbursement receipts
func (ctrl *ReimbursementController) UploadReceipt(c *gin.Context) {
	// Get reimbursement ID from URL
	reimID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reimbursement ID"})
		return
	}

	// Verify reimbursement exists
	_, err = ctrl.service.GetByID(reimID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reimbursement not found"})
		return
	}

	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	// Validate file size (max 5MB)
	if file.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File size exceeds 5MB limit"})
		return
	}

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".pdf": true}
	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File type not allowed. Only JPG, PNG, and PDF are accepted"})
		return
	}

	// Create upload directory if it doesn't exist
	uploadDir := "uploads/receipts"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	// Generate unique filename
	timestamp := time.Now().UnixNano()
	filename := fmt.Sprintf("%d_%d%s", reimID, timestamp, ext)
	filePath := filepath.Join(uploadDir, filename)

	// Save file to disk
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Create receipt record in database
	receipt := &models.Receipt{
		Path:     "/" + filepath.ToSlash(filePath), // Convert to forward slashes for URL
		Uploaded: time.Now(),
		ReimID:   reimID,
	}

	if err := ctrl.receiptService.Create(receipt); err != nil {
		// Clean up the file if database insert fails
		os.Remove(filePath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save receipt record"})
		return
	}

	c.JSON(http.StatusCreated, receipt)
}

// DeleteReceipt removes a receipt and its associated file
func (ctrl *ReimbursementController) DeleteReceipt(c *gin.Context) {
	receiptID, err := strconv.Atoi(c.Param("receipt_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid receipt ID"})
		return
	}

	// Get the receipt to find the file path
	receipt, err := ctrl.receiptService.GetByID(receiptID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Receipt not found"})
		return
	}

	// Delete from database first
	if err := ctrl.receiptService.Delete(receiptID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete receipt"})
		return
	}

	// Remove file from disk (ignore errors as the DB record is already deleted)
	filePath := strings.TrimPrefix(receipt.Path, "/")
	os.Remove(filePath)

	c.JSON(http.StatusOK, gin.H{"message": "Receipt deleted"})
}

//

func mustUserID(c *gin.Context) uint {
	// ✅ 兼容不同 middleware 可能塞的 key
	for _, key := range []string{"user_id", "userID", "userId"} {
		if v, ok := c.Get(key); ok && v != nil {
			switch t := v.(type) {
			case uint:
				return t
			case int:
				if t < 0 {
					return 0
				}
				return uint(t)
			case int64:
				if t < 0 {
					return 0
				}
				return uint(t)
			case float64:
				if t < 0 {
					return 0
				}
				return uint(t)
			case string:
				n, err := strconv.ParseUint(t, 10, 64)
				if err != nil {
					return 0
				}
				return uint(n)
			}
		}
	}

	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing user id in context"})
	return 0
}

func mustRoleName(c *gin.Context) string {
	// ✅ 先吃 role_name / roleName
	for _, key := range []string{"role_name", "roleName"} {
		if v, ok := c.Get(key); ok && v != nil {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}

	// ✅ 再退回用 roleID 推斷（你的 RBACMiddleware 就是用 roleID）
	if v, ok := c.Get("roleID"); ok && v != nil {
		var rid int
		switch t := v.(type) {
		case int:
			rid = t
		case int64:
			rid = int(t)
		case uint:
			rid = int(t)
		case float64:
			rid = int(t)
		}
		// ⚠️ 這個對應是「你資料庫第一次 seed」通常會是：
		// 1 Admin, 2 Superuser, 3 Member, 4 Forbidden
		switch rid {
		case 1:
			return "Admin"
		case 2:
			return "Superuser"
		case 3:
			return "Member"
		case 4:
			return "Forbidden"
		}
	}

	return ""
}

func isMember(c *gin.Context) bool {
	role := strings.ToLower(strings.TrimSpace(mustRoleName(c)))
	return role == "member"
}
