package handlers

import (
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
		var err error
		if status != "" {
			devices, err = deviceRepo.ListByStatus(c.Request.Context(), status, pagination.Limit, (pagination.Page-1)*pagination.Limit)
		} else {
			devices, err = deviceRepo.List(c.Request.Context(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
		}
		if err != nil {
			response.InternalError(c, "Failed to fetch devices")
			return
		}

		total := len(devices) // placeholder
		metaMap := helpers.BuildPaginationMeta(pagination, total)
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}

		response.PaginatedSuccess(c, "Devices fetched successfully", devices, paginationMeta)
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

		if err := deviceRepo.Create(c.Request.Context(), &device); err != nil {
			response.InternalError(c, "Failed to register device")
			return
		}
		response.Created(c, "Device registered successfully", device)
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
		if err != nil {
			response.InternalError(c, "Failed to fetch device")
			return
		}
		if device == nil {
			response.NotFound(c, "Device not found")
			return
		}
		response.Success(c, "Device fetched successfully", device)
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

		if updates.AssetTag != nil {
			device.AssetTag = updates.AssetTag
		}
		if updates.Brand != "" {
			device.Brand = updates.Brand
		}
		if updates.Model != "" {
			device.Model = updates.Model
		}
		if updates.FrontPhotoURL != "" {
			device.FrontPhotoURL = updates.FrontPhotoURL
		}
		if updates.BackPhotoURL != "" {
			device.BackPhotoURL = updates.BackPhotoURL
		}

		if userIDStr, ok := middleware.GetUserID(c); ok {
			if uid, err := uuid.Parse(userIDStr); err == nil {
				device.UpdatedBy = &uid
			}
		}

		if err := deviceRepo.Update(c.Request.Context(), device); err != nil {
			response.InternalError(c, "Failed to update device")
			return
		}
		response.Success(c, "Device updated successfully", device)
	}
}

func ApproveDeviceHandler(deviceRepo repository.DeviceRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" && role != "security_manager" {
			response.Forbidden(c, "Insufficient permissions")
			return
		}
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

		userIDStr, _ := middleware.GetUserID(c)
		approverID, _ := uuid.Parse(userIDStr)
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
			Details:    models.JSONB{"status": "approved"},
		})

		response.Success(c, "Device approved successfully", device)
	}
}

func RejectDeviceHandler(deviceRepo repository.DeviceRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" && role != "security_manager" {
			response.Forbidden(c, "Insufficient permissions")
			return
		}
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

		var req struct {
			Reason string `json:"rejection_reason" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "rejection_reason")
			return
		}

		userIDStr, _ := middleware.GetUserID(c)
		approverID, _ := uuid.Parse(userIDStr)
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