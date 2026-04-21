package handlers

import (
	"context"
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

type ScanRequest struct {
	DeviceQRToken string `json:"device_qr_token" binding:"required"`
	GateID        string `json:"gate_id" binding:"required,uuid"`
}

func ProcessScanHandler(
	scanRepo repository.ScanEventRepository,
	deviceRepo repository.DeviceRepository,
	userRepo repository.UserRepository,
	visitRepo repository.VisitRepository,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		guardIDStr, ok := middleware.GetUserID(c)
		if !ok {
			response.Unauthorized(c, "Authentication required")
			return
		}
		guardID, _ := uuid.Parse(guardIDStr)

		var req ScanRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}
		gateID, _ := uuid.Parse(req.GateID)

		device, err := deviceRepo.GetByQRToken(c.Request.Context(), req.DeviceQRToken)
		if err != nil || device == nil {
			recordScan(scanRepo, nil, nil, guardID, gateID, "scan", false, "Device not found")
			response.NotFound(c, "Device not found")
			return
		}

		if device.Status != "approved" {
			reason := "Device is not approved"
			recordScan(scanRepo, &device.ID, nil, guardID, gateID, "scan", false, reason)
			response.Forbidden(c, reason)
			return
		}

		var userID *uuid.UUID
		allowed := false
		failureReason := ""

		switch device.OwnerType {
		case "employee":
			user, err := userRepo.GetByID(c.Request.Context(), device.OwnerID)
			if err != nil || user == nil || !user.IsActive {
				failureReason = "User not found or inactive"
			} else {
				userID = &user.ID
				allowed = true
			}
		case "visitor":
			visitorID := device.OwnerID
			visits, err := visitRepo.GetActiveVisits(c.Request.Context(), visitorID)
			if err != nil || len(visits) == 0 {
				failureReason = "No active visit found"
			} else {
				allowed = true
			}
		default:
			failureReason = "Unknown owner type"
		}

		recordScan(scanRepo, &device.ID, userID, guardID, gateID, "scan", allowed, failureReason)

		if allowed {
			response.Success(c, "Access granted", gin.H{
				"allowed": true,
				"device":  device,
			})
		} else {
			response.Error(c, http.StatusForbidden, failureReason, "ACCESS_DENIED", failureReason, "")
		}
	}
}

func recordScan(scanRepo repository.ScanEventRepository, deviceID, userID *uuid.UUID, guardID, gateID uuid.UUID, action string, success bool, reason string) {
	event := &models.ScanEvent{
		DeviceID:      deviceID,
		UserID:        userID,
		GuardID:       guardID,
		GateID:        gateID,
		Action:        action,
		IsSuccessful:  success,
		FailureReason: reason,
		Timestamp:     time.Now(),
	}
	_ = scanRepo.Create(context.Background(), event)
}

func ListScanEventsHandler(scanRepo repository.ScanEventRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)

		events, err := scanRepo.ListByTimeRange(c.Request.Context(), time.Now().Add(-24*time.Hour), time.Now(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
		if err != nil {
			response.InternalError(c, "Failed to fetch scan events")
			return
		}

		total := len(events) // placeholder
		metaMap := helpers.BuildPaginationMeta(pagination, total)
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}

		response.PaginatedSuccess(c, "Scan events fetched successfully", events, paginationMeta)
	}
}