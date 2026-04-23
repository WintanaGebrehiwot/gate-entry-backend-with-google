package handlers

import (
	"net/http"
	"time"

	"gate_entry/internal/helpers"
	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ListDevicesHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		status := c.Query("status")

		var devices []models.Device
		var total int64
		var err error

		if status != "" {
			devices, total, err = deviceRepo.ListByStatusWithCount(c.Request.Context(), status, pagination.Limit, (pagination.Page-1)*pagination.Limit)
		} else {
			devices, total, err = deviceRepo.ListWithCount(c.Request.Context(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
		}
		if err != nil {
			response.InternalError(c, "Failed to fetch devices")
			return
		}

		metaMap := helpers.BuildPaginationMeta(pagination, int(total))
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}

		response.PaginatedSuccess(c, "Devices fetched", devices, paginationMeta)
	}
}

func ListPendingDevicesHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		devices, total, err := deviceRepo.ListByStatusWithCount(c.Request.Context(), "pending_approval", pagination.Limit, (pagination.Page-1)*pagination.Limit)
		if err != nil {
			response.InternalError(c, "Failed to fetch pending devices")
			return
		}
		metaMap := helpers.BuildPaginationMeta(pagination, int(total))
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}
		response.PaginatedSuccess(c, "Pending devices fetched", devices, paginationMeta)
	}
}

func RegisterDeviceHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var device models.Device
		if err := c.ShouldBindJSON(&device); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		device.Status = "pending_approval"
		device.CreatedAt = time.Now()
		device.UpdatedAt = time.Now()

		if userIDStr, ok := middleware.GetUserID(c); ok {
			if uid, err := uuid.Parse(userIDStr); err == nil {
				device.CreatedBy = &uid
			}
		}

		// Generate QR token if not provided
		if device.QRToken == nil {
			token := uuid.New().String()
			device.QRToken = &token
		}

		if err := deviceRepo.Create(c.Request.Context(), &device); err != nil {
			response.InternalError(c, "Failed to register device")
			return
		}
		response.Created(c, "Device registered", device)
	}
}

func GetDeviceHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		device, err := deviceRepo.GetByID(c.Request.Context(), id)
		if err != nil || device == nil {
			response.NotFound(c, "Device not found")
			return
		}
		response.Success(c, "Device fetched", device)
	}
}

func UpdateDeviceHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		device, err := deviceRepo.GetByID(c.Request.Context(), id)
		if err != nil || device == nil {
			response.NotFound(c, "Device not found")
			return
		}

		var updates models.Device
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		device.AssetTag = updates.AssetTag
		device.Brand = updates.Brand
		device.Model = updates.Model
		device.FrontPhotoURL = updates.FrontPhotoURL
		device.BackPhotoURL = updates.BackPhotoURL
		device.Status = updates.Status

		if userIDStr, ok := middleware.GetUserID(c); ok {
			if uid, err := uuid.Parse(userIDStr); err == nil {
				device.UpdatedBy = &uid
			}
		}

		if err := deviceRepo.Update(c.Request.Context(), device); err != nil {
			response.InternalError(c, "Failed to update device")
			return
		}
		response.Success(c, "Device updated", device)
	}
}

func PatchDeviceHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		var updates map[string]interface{}
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}
		if err := deviceRepo.UpdateFields(c.Request.Context(), id, updates); err != nil {
			response.InternalError(c, "Update failed")
			return
		}
		updated, _ := deviceRepo.GetByID(c.Request.Context(), id)
		response.Success(c, "Device updated", updated)
	}
}

func ApproveDeviceHandler(deviceRepo repository.DeviceRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		device, err := deviceRepo.GetByID(c.Request.Context(), id)
		if err != nil || device == nil {
			response.NotFound(c, "Device not found")
			return
		}
		if device.Status != "pending_approval" {
			response.ValidationError(c, "Device is not pending approval", "status")
			return
		}

		approverIDStr, _ := middleware.GetUserID(c)
		approverID, err := uuid.Parse(approverIDStr)
		if err != nil {
			response.InternalError(c, "Invalid approver ID")
			return
		}
		now := time.Now()
		device.Status = "approved"
		device.ApprovedBy = &approverID
		device.ApprovedAt = &now

		if err := deviceRepo.Update(c.Request.Context(), device); err != nil {
			response.InternalError(c, "Failed to approve device")
			return
		}

		auditRepo.Create(c.Request.Context(), &models.AuditLog{
			ActorID:    &approverID,
			Action:     "approve_device",
			TargetType: "device",
			TargetID:   &device.ID,
		})

		response.Success(c, "Device approved", device)
	}
}

func RejectDeviceHandler(deviceRepo repository.DeviceRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		device, err := deviceRepo.GetByID(c.Request.Context(), id)
		if err != nil || device == nil {
			response.NotFound(c, "Device not found")
			return
		}
		if device.Status != "pending_approval" {
			response.ValidationError(c, "Device is not pending approval", "status")
			return
		}

		var req struct{ Reason string `json:"rejection_reason" binding:"required"` }
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "rejection_reason")
			return
		}

		approverIDStr, _ := middleware.GetUserID(c)
		approverID, err := uuid.Parse(approverIDStr)
		if err != nil {
			response.InternalError(c, "Invalid approver ID")
			return
		}
		now := time.Now()
		device.Status = "rejected"
		device.ApprovedBy = &approverID
		device.ApprovedAt = &now
		device.RejectionReason = req.Reason

		if err := deviceRepo.Update(c.Request.Context(), device); err != nil {
			response.InternalError(c, "Failed to reject device")
			return
		}

		auditRepo.Create(c.Request.Context(), &models.AuditLog{
			ActorID:    &approverID,
			Action:     "reject_device",
			TargetType: "device",
			TargetID:   &device.ID,
			Details:    models.JSONB{"reason": req.Reason},
		})

		response.Success(c, "Device rejected", device)
	}
}

func GenerateStickerHandler(deviceRepo repository.DeviceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid device ID", "id")
			return
		}
		device, err := deviceRepo.GetByID(c.Request.Context(), id)
		if err != nil || device == nil {
			response.NotFound(c, "Device not found")
			return
		}
		// Stub: return HTML
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, "<h1>Sticker for %s</h1><p>QR Token: %s</p>", *device.AssetTag, *device.QRToken)
	}
}