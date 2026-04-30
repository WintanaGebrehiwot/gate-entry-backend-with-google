package handlers

import (
	"time"

	"gate_entry/internal/helpers"
	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"
	"gate_entry/types"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ListSchedulesHandler returns paginated schedules with optional filters.
func ListSchedulesHandler(scheduleRepo repository.ScheduleRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !middleware.HasPermission(c, types.PermManageSchedules) {
			response.Forbidden(c, "Insufficient permissions")
			return
		}

		pagination := helpers.GetPagination(c)
		filter := repository.ScheduleFilter{
			Limit:  pagination.Limit,
			Offset: (pagination.Page - 1) * pagination.Limit,
		}

		// Optional filters
		if guardIDStr := c.Query("guard_id"); guardIDStr != "" {
			guardID, err := uuid.Parse(guardIDStr)
			if err != nil {
				response.ValidationError(c, "Invalid guard_id", "guard_id")
				return
			}
			filter.GuardID = &guardID
		}
		if gateIDStr := c.Query("gate_id"); gateIDStr != "" {
			gateID, err := uuid.Parse(gateIDStr)
			if err != nil {
				response.ValidationError(c, "Invalid gate_id", "gate_id")
				return
			}
			filter.GateID = &gateID
		}
		if status := c.Query("status"); status != "" {
			if status != "active" && status != "completed" && status != "cancelled" {
				response.ValidationError(c, "Invalid status value", "status")
				return
			}
			filter.Status = status
		}
		if startStr := c.Query("start_time"); startStr != "" {
			startTime, err := time.Parse(time.RFC3339, startStr)
			if err != nil {
				response.ValidationError(c, "Invalid start_time", "start_time")
				return
			}
			filter.StartTime = &startTime
		}
		if endStr := c.Query("end_time"); endStr != "" {
			endTime, err := time.Parse(time.RFC3339, endStr)
			if err != nil {
				response.ValidationError(c, "Invalid end_time", "end_time")
				return
			}
			filter.EndTime = &endTime
		}

		schedules, total, err := scheduleRepo.ListWithFilter(c.Request.Context(), filter)
		if err != nil {
			response.InternalError(c, "Failed to fetch schedules")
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

		response.PaginatedSuccess(c, "Schedules fetched", schedules, paginationMeta)
	}
}

// CreateScheduleHandler creates a new guard schedule.
func CreateScheduleHandler(
	scheduleRepo repository.ScheduleRepository,
	userRepo repository.UserRepository,
	gateRepo repository.GateRepository,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !middleware.HasPermission(c, types.PermManageSchedules) {
			response.Forbidden(c, "Insufficient permissions")
			return
		}

		var req types.CreateScheduleRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		// Validate guard exists and has role 'guard'
		guard, err := userRepo.GetByID(c.Request.Context(), req.GuardID)
		if err != nil || guard == nil || guard.Role != types.RoleGuard {
			response.ValidationError(c, "Invalid guard ID or user is not a guard", "guard_id")
			return
		}

		// Validate gate exists
		gate, err := gateRepo.GetByID(c.Request.Context(), req.GateID)
		if err != nil || gate == nil {
			response.ValidationError(c, "Invalid gate ID", "gate_id")
			return
		}

		// Validate time range
		if req.EndTime.Before(req.StartTime) || req.EndTime.Equal(req.StartTime) {
			response.ValidationError(c, "end_time must be after start_time", "end_time")
			return
		}
		if req.StartTime.Before(time.Now()) {
			response.ValidationError(c, "start_time must be in the future", "start_time")
			return
		}

		status := req.Status
		if status == "" {
			status = "active"
		}
		if status != "active" && status != "completed" && status != "cancelled" {
			response.ValidationError(c, "Invalid status", "status")
			return
		}

		schedule := &models.Schedule{
			GuardID:   req.GuardID,
			GateID:    req.GateID,
			StartTime: req.StartTime,
			EndTime:   req.EndTime,
			Status:    status,
		}

		// Set creator if available
		if userIDStr, ok := middleware.GetUserID(c); ok {
			if uid, err := uuid.Parse(userIDStr); err == nil {
				schedule.CreatedBy = &uid
			}
		}

		if err := scheduleRepo.Create(c.Request.Context(), schedule); err != nil {
			response.InternalError(c, "Failed to create schedule")
			return
		}

		response.Created(c, "Schedule created", schedule)
	}
}

// GetScheduleHandler returns a single schedule by ID.
func GetScheduleHandler(scheduleRepo repository.ScheduleRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !middleware.HasPermission(c, types.PermManageSchedules) {
			response.Forbidden(c, "Insufficient permissions")
			return
		}

		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid schedule ID", "id")
			return
		}

		schedule, err := scheduleRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			response.InternalError(c, "Failed to fetch schedule")
			return
		}
		if schedule == nil {
			response.NotFound(c, "Schedule not found")
			return
		}

		response.Success(c, "Schedule fetched", schedule)
	}
}

// UpdateScheduleHandler partially updates a schedule (PATCH).
func UpdateScheduleHandler(scheduleRepo repository.ScheduleRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !middleware.HasPermission(c, types.PermManageSchedules) {
			response.Forbidden(c, "Insufficient permissions")
			return
		}

		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid schedule ID", "id")
			return
		}

		var req types.UpdateScheduleRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		schedule, err := scheduleRepo.GetByID(c.Request.Context(), id)
		if err != nil || schedule == nil {
			response.NotFound(c, "Schedule not found")
			return
		}

		if req.StartTime != nil {
			schedule.StartTime = *req.StartTime
		}
		if req.EndTime != nil {
			schedule.EndTime = *req.EndTime
		}
		if req.Status != nil {
			if *req.Status != "active" && *req.Status != "completed" && *req.Status != "cancelled" {
				response.ValidationError(c, "Invalid status", "status")
				return
			}
			schedule.Status = *req.Status
		}

		// Basic time validation
		if schedule.EndTime.Before(schedule.StartTime) || schedule.EndTime.Equal(schedule.StartTime) {
			response.ValidationError(c, "end_time must be after start_time", "end_time")
			return
		}

		if err := scheduleRepo.Update(c.Request.Context(), schedule); err != nil {
			response.InternalError(c, "Failed to update schedule")
			return
		}

		response.Success(c, "Schedule updated", schedule)
	}
}

// DeleteScheduleHandler deletes a schedule.
func DeleteScheduleHandler(scheduleRepo repository.ScheduleRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !middleware.HasPermission(c, types.PermManageSchedules) {
			response.Forbidden(c, "Insufficient permissions")
			return
		}

		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid schedule ID", "id")
			return
		}

		if err := scheduleRepo.Delete(c.Request.Context(), id); err != nil {
			response.InternalError(c, "Failed to delete schedule")
			return
		}

		response.NoContent(c)
	}
}

// GetMySchedulesHandler returns the authenticated guard's own schedules.
func GetMySchedulesHandler(scheduleRepo repository.ScheduleRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr, ok := middleware.GetUserID(c)
		if !ok {
			response.Unauthorized(c, "Authentication required")
			return
		}
		guardID, err := uuid.Parse(userIDStr)
		if err != nil {
			response.ValidationError(c, "Invalid user ID", "")
			return
		}

		schedules, err := scheduleRepo.ListByGuard(c.Request.Context(), guardID, 100, 0)
		if err != nil {
			response.InternalError(c, "Failed to fetch schedules")
			return
		}

		response.Success(c, "Schedules fetched", schedules)
	}
}