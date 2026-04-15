package handlers

import (
	"net/http"

	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ListVisitorsHandler(visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		blacklisted := c.Query("blacklisted")
		var visitors []models.Visitor
		var err error
		if blacklisted == "true" {
			visitors, err = visitorRepo.ListBlacklisted(c.Request.Context(), 100, 0)
		} else {
			visitors, err = visitorRepo.List(c.Request.Context(), 100, 0)
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, visitors)
	}
}

func CreateVisitorHandler(visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var visitor models.Visitor
		if err := c.ShouldBindJSON(&visitor); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := visitorRepo.Create(c.Request.Context(), &visitor); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, visitor)
	}
}

func GetVisitorHandler(visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid visitor ID"})
			return
		}
		visitor, err := visitorRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if visitor == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Visitor not found"})
			return
		}
		c.JSON(http.StatusOK, visitor)
	}
}

func UpdateVisitorHandler(visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid visitor ID"})
			return
		}
		visitor, err := visitorRepo.GetByID(c.Request.Context(), id)
		if err != nil || visitor == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Visitor not found"})
			return
		}
		var updates models.Visitor
		if err := c.ShouldBindJSON(&updates); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Apply allowed fields
		if updates.FullName != "" {
			visitor.FullName = updates.FullName
		}
		if updates.PhoneNumber != "" {
			visitor.PhoneNumber = updates.PhoneNumber
		}
		if updates.Email != "" {
			visitor.Email = updates.Email
		}
		if updates.CompanyName != "" {
			visitor.CompanyName = updates.CompanyName
		}
		if updates.IDCardNumber != "" {
			visitor.IDCardNumber = updates.IDCardNumber
		}
		// Blacklist handled separately
		if err := visitorRepo.Update(c.Request.Context(), visitor); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, visitor)
	}
}

func BlacklistVisitorHandler(visitorRepo repository.VisitorRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" && role != "security_manager" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			return
		}
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid visitor ID"})
			return
		}
		visitor, err := visitorRepo.GetByID(c.Request.Context(), id)
		if err != nil || visitor == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Visitor not found"})
			return
		}

		var req struct {
			Reason string `json:"reason" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		visitor.IsBlacklisted = true
		visitor.BlacklistReason = req.Reason
		if err := visitorRepo.Update(c.Request.Context(), visitor); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		userIDStr, _ := middleware.GetUserID(c)
		actorID, _ := uuid.Parse(userIDStr)
		auditRepo.Create(c.Request.Context(), &models.AuditLog{
			ActorID:    &actorID,
			Action:     "blacklist_visitor",
			TargetType: "visitor",
			TargetID:   &visitor.ID,
			Details:    models.JSONB{"reason": req.Reason},
		})

		c.JSON(http.StatusOK, visitor)
	}
}