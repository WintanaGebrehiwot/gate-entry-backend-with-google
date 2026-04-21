package handlers

import (
	"net/http"
	"time"

	"gate_entry/internal/middleware"
	"gate_entry/internal/models"   // <-- ADD THIS
	"gate_entry/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ListAuditLogsHandler(auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" && role != "security_manager" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}

		actorIDStr := c.Query("actor_id")
		targetType := c.Query("target_type")
		targetIDStr := c.Query("target_id")

		var logs []models.AuditLog
		var err error

		if actorIDStr != "" {
			actorID, err := uuid.Parse(actorIDStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid actor_id"})
				return
			}
			logs, err = auditRepo.ListByActor(c.Request.Context(), actorID, 100, 0)
		} else if targetType != "" && targetIDStr != "" {
			targetID, err := uuid.Parse(targetIDStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target_id"})
				return
			}
			logs, err = auditRepo.ListByTarget(c.Request.Context(), targetType, targetID, 100, 0)
		} else {
			// Default: last 7 days
			now := time.Now()
			logs, err = auditRepo.ListByTimeRange(c.Request.Context(), now.AddDate(0, 0, -7), now, 100, 0)
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, logs)
	}
}