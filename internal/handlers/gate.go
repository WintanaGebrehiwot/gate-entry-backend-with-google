package handlers

import (
	"net/http"

	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ListGatesHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		gates, err := gateRepo.List(c.Request.Context(), 100, 0)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gates)
	}
}

func CreateGateHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}

		var gate models.Gate
		if err := c.ShouldBindJSON(&gate); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := gateRepo.Create(c.Request.Context(), &gate); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gate)
	}
}

func GetGateHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid gate ID"})
			return
		}
		gate, err := gateRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if gate == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Gate not found"})
			return
		}
		c.JSON(http.StatusOK, gate)
	}
}

func UpdateGateHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid gate ID"})
			return
		}
		gate, err := gateRepo.GetByID(c.Request.Context(), id)
		if err != nil || gate == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Gate not found"})
			return
		}
		var updates models.Gate
		if err := c.ShouldBindJSON(&updates); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// Apply updates
		if updates.GateName != "" {
			gate.GateName = updates.GateName
		}
		if updates.Location != "" {
			gate.Location = updates.Location
		}
		if updates.Description != "" {
			gate.Description = updates.Description
		}
		if err := gateRepo.Update(c.Request.Context(), gate); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gate)
	}
}

func DeleteGateHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid gate ID"})
			return
		}
		if err := gateRepo.Delete(c.Request.Context(), id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusNoContent, nil)
	}
}