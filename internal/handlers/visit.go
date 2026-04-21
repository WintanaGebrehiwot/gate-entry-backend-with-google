package handlers

import (
	"net/http"
	"time"

	"gate_entry/internal/models"
	"gate_entry/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ListVisitsHandler(visitRepo repository.VisitRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		visitorIDStr := c.Query("visitor_id")
		var visits []models.Visit
		var err error
		if visitorIDStr != "" {
			visitorID, err := uuid.Parse(visitorIDStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid visitor_id"})
				return
			}
			visits, err = visitRepo.GetByVisitor(c.Request.Context(), visitorID, 100, 0)
		} else {
			// Not implemented in repo: a general list, but we can do visitor-based for now.
			c.JSON(http.StatusBadRequest, gin.H{"error": "visitor_id query parameter required"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, visits)
	}
}

func CreateVisitHandler(visitRepo repository.VisitRepository, visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var visit models.Visit
		if err := c.ShouldBindJSON(&visit); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Verify visitor exists and is not blacklisted
		visitor, err := visitorRepo.GetByID(c.Request.Context(), visit.VisitorID)
		if err != nil || visitor == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Visitor not found"})
			return
		}
		if visitor.IsBlacklisted {
			c.JSON(http.StatusForbidden, gin.H{"error": "Visitor is blacklisted"})
			return
		}
		// Validate dates
		if visit.ValidFrom.IsZero() || visit.ValidUntil.IsZero() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "valid_from and valid_until are required"})
			return
		}
		if visit.ValidUntil.Before(visit.ValidFrom) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "valid_until must be after valid_from"})
			return
		}
		if visit.Status == "" {
			visit.Status = "active"
		}
		visit.CreatedAt = time.Now()

		if err := visitRepo.Create(c.Request.Context(), &visit); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, visit)
	}
}

func GetVisitHandler(visitRepo repository.VisitRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid visit ID"})
			return
		}
		visit, err := visitRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if visit == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Visit not found"})
			return
		}
		c.JSON(http.StatusOK, visit)
	}
}