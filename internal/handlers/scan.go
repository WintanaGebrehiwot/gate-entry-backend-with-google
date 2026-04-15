package handlers

import (
	"net/http"
	"time"
	"context"  
	
	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"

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
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		guardID, _ := uuid.Parse(guardIDStr)

		var req ScanRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		gateID, _ := uuid.Parse(req.GateID)

		// Find device by QR token
		device, err := deviceRepo.GetByQRToken(c.Request.Context(), req.DeviceQRToken)
		if err != nil || device == nil {
			recordScan(scanRepo, nil, nil, guardID, gateID, "scan", false, "Device not found")
			c.JSON(http.StatusNotFound, gin.H{"error": "Device not found", "allowed": false})
			return
		}

		// Check device status
		if device.Status != "approved" {
			reason := "Device is not approved"
			recordScan(scanRepo, &device.ID, nil, guardID, gateID, "scan", false, reason)
			c.JSON(http.StatusForbidden, gin.H{"error": reason, "allowed": false})
			return
		}

		// Determine owner type and check access
		var userID *uuid.UUID
		allowed := false
		failureReason := ""

		switch device.OwnerType {
		case "employee":
			// Find user
			user, err := userRepo.GetByID(c.Request.Context(), device.OwnerID)
			if err != nil || user == nil || !user.IsActive {
				failureReason = "User not found or inactive"
			} else {
				userID = &user.ID
				// Employee always allowed if active and device approved
				allowed = true
			}
		case "visitor":
			visitorID := device.OwnerID
			// Check active visit
			visits, err := visitRepo.GetActiveVisits(c.Request.Context(), visitorID)
			if err != nil || len(visits) == 0 {
				failureReason = "No active visit found"
			} else {
				// Visitor allowed if any active visit exists
				allowed = true
				// userID stays nil for visitors (or we could set it to a special value)
			}
		default:
			failureReason = "Unknown owner type"
		}

		// Record scan event
		recordScan(scanRepo, &device.ID, userID, guardID, gateID, "scan", allowed, failureReason)

		if allowed {
			c.JSON(http.StatusOK, gin.H{
				"allowed": true,
				"device":  device,
				"message": "Access granted",
			})
		} else {
			c.JSON(http.StatusForbidden, gin.H{
				"allowed": false,
				"reason":  failureReason,
			})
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
	_ = scanRepo.Create(context.Background(), event) // Background context to not block response
}

func ListScanEventsHandler(scanRepo repository.ScanEventRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Filter by query params: device_id, user_id, guard_id, gate_id, start, end
		limit := 100
		offset := 0
		var events []models.ScanEvent
		var err error

		// For simplicity, return all recent events (could implement filtering later)
		events, err = scanRepo.ListByTimeRange(c.Request.Context(), time.Now().Add(-24*time.Hour), time.Now(), limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, events)
	}
}