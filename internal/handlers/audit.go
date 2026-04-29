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

// ListAuditLogsHandler godoc
// @Summary      List audit logs
// @Description  Returns paginated audit log entries, filterable by actor, target, or date range (defaults to last 7 days)
// @Tags         audit
// @Produce      json
// @Param        page         query     int     false  "Page number"              default(1)
// @Param        limit        query     int     false  "Items per page"           default(20)
// @Param        actor_id     query     string  false  "Filter by actor ID"
// @Param        target_type  query     string  false  "Filter by target type"
// @Param        target_id    query     string  false  "Filter by target ID"
// @Success      200          {object}  response.ApiResponse{data=[]models.AuditLog}
// @Failure      403          {object}  response.ApiResponse
// @Failure      500          {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/audit-logs [get]
func ListAuditLogsHandler(auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" && role != "security_manager" {
			response.Forbidden(c, "Admin access required")
			return
		}

		pagination := helpers.GetPagination(c)

		actorIDStr := c.Query("actor_id")
		targetType := c.Query("target_type")
		targetIDStr := c.Query("target_id")

		var logs []models.AuditLog
		var err error

		if actorIDStr != "" {
			actorID, err := uuid.Parse(actorIDStr)
			if err != nil {
				response.ValidationError(c, "Invalid actor_id", "actor_id")
				return
			}
			logs, err = auditRepo.ListByActor(c.Request.Context(), actorID, pagination.Limit, (pagination.Page-1)*pagination.Limit)
		} else if targetType != "" && targetIDStr != "" {
			targetID, err := uuid.Parse(targetIDStr)
			if err != nil {
				response.ValidationError(c, "Invalid target_id", "target_id")
				return
			}
			logs, err = auditRepo.ListByTarget(c.Request.Context(), targetType, targetID, pagination.Limit, (pagination.Page-1)*pagination.Limit)
		} else {
			now := time.Now()
			logs, err = auditRepo.ListByTimeRange(c.Request.Context(), now.AddDate(0, 0, -7), now, pagination.Limit, (pagination.Page-1)*pagination.Limit)
		}

		if err != nil {
			response.InternalError(c, "Failed to fetch audit logs")
			return
		}

		// Placeholder total count – replace with actual total count query
		total := len(logs)
		metaMap := helpers.BuildPaginationMeta(pagination, total)
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}

		response.PaginatedSuccess(c, "Audit logs fetched successfully", logs, paginationMeta)
	}
}

// GetAuditLogHandler godoc
// @Summary      Get audit log by ID
// @Description  Returns a single audit log entry
// @Tags         audit
// @Produce      json
// @Param        id   path      string  true  "Audit Log ID"
// @Success      200  {object}  response.ApiResponse{data=models.AuditLog}
// @Failure      400  {object}  response.ApiResponse
// @Failure      403  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Failure      500  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/audit-logs/{id} [get]
func GetAuditLogHandler(auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" && role != "security_manager" {
			response.Forbidden(c, "Admin access required")
			return
		}

		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid audit log ID", "id")
			return
		}
		log, err := auditRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			response.InternalError(c, "Failed to fetch audit log")
			return
		}
		if log == nil {
			response.NotFound(c, "Audit log entry not found")
			return
		}
		response.Success(c, "Audit log fetched", log)
	}
} 