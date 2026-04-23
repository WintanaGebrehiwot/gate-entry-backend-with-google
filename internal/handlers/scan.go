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

// ProcessScanHandler godoc
// @Summary      Process a gate scan
// @Description  Validates the scanned QR token, checks device approval and active visits, then grants or denies access
// @Tags         scans
// @Accept       json
// @Produce      json
// @Param        request  body      ScanRequest  true  "Scan details"
// @Success      200      {object}  response.ApiResponse{data=object{allowed=bool,device=models.Device}}
// @Failure      400      {object}  response.ApiResponse
// @Failure      403      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/scan [post]
func ProcessScanHandler(
	scanRepo repository.ScanEventRepository,
	deviceRepo repository.DeviceRepository,
	userRepo repository.UserRepository,
	visitRepo repository.VisitRepository,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		guardIDStr, _ := middleware.GetUserID(c)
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
			visits, err := visitRepo.GetActiveVisits(c.Request.Context(), device.OwnerID)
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

// ListScanEventsHandler godoc
// @Summary      List scan events
// @Description  Returns a paginated list of scan events, filterable by gate, guard, and success status
// @Tags         scans
// @Produce      json
// @Param        page      query     int     false  "Page number"           default(1)
// @Param        limit     query     int     false  "Items per page"        default(20)
// @Param        gate_id   query     string  false  "Filter by gate ID"
// @Param        guard_id  query     string  false  "Filter by guard ID"
// @Param        success   query     string  false  "Filter by success (true/false)"
// @Success      200       {object}  response.ApiResponse{data=[]models.ScanEvent}
// @Failure      500       {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/scan-events [get]
func ListScanEventsHandler(scanRepo repository.ScanEventRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		gateIDStr := c.Query("gate_id")
		guardIDStr := c.Query("guard_id")
		successStr := c.Query("success")

		var events []models.ScanEvent
		var total int64
		var err error

		filter := repository.ScanEventFilter{
			GateID:    gateIDStr,
			GuardID:   guardIDStr,
			Success:   successStr,
			Limit:     pagination.Limit,
			Offset:    (pagination.Page - 1) * pagination.Limit,
		}

		events, total, err = scanRepo.ListWithFilter(c.Request.Context(), filter)
		if err != nil {
			response.InternalError(c, "Failed to fetch scan events")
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

		response.PaginatedSuccess(c, "Scan events fetched", events, paginationMeta)
	}
}

// GetScanEventHandler godoc
// @Summary      Get scan event by ID
// @Tags         scans
// @Produce      json
// @Param        id   path      string  true  "Scan Event ID"
// @Success      200  {object}  response.ApiResponse{data=models.ScanEvent}
// @Failure      400  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Failure      500  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/scan-events/{id} [get]
func GetScanEventHandler(scanRepo repository.ScanEventRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := uuid.Parse(c.Param("id"))
		event, err := scanRepo.GetByID(c.Request.Context(), id)
		if err != nil || event == nil {
			response.NotFound(c, "Scan event not found")
			return
		}
		response.Success(c, "Scan event fetched", event)
	}
}

// GetGuardDailyScansHandler godoc
// @Summary      Get guard's own daily scans
// @Description  Returns all scan events made by the authenticated guard today
// @Tags         scans
// @Produce      json
// @Success      200  {object}  response.ApiResponse{data=[]models.ScanEvent}
// @Failure      500  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/guards/me/scans [get]
func GetGuardDailyScansHandler(scanRepo repository.ScanEventRepository, userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, _ := middleware.GetUserID(c)
		guardID, _ := uuid.Parse(userIDStr)

		startOfDay := time.Now().Truncate(24 * time.Hour)
		endOfDay := startOfDay.Add(24 * time.Hour)

		events, err := scanRepo.ListByGuardAndTimeRange(c.Request.Context(), guardID, startOfDay, endOfDay)
		if err != nil {
			response.InternalError(c, "Failed to fetch daily scans")
			return
		}
		response.Success(c, "Daily scans fetched", events)
	}
}