package handlers

import (
	"gate_entry/internal/helpers"
	"gate_entry/internal/middleware"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ListGatesHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		gates, err := gateRepo.List(c.Request.Context(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
		if err != nil {
			response.InternalError(c, "Failed to fetch gates")
			return
		}

		total := len(gates) // placeholder
		metaMap := helpers.BuildPaginationMeta(pagination, total)
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}

		response.PaginatedSuccess(c, "Gates fetched successfully", gates, paginationMeta)
	}
}

func CreateGateHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			response.Forbidden(c, "Admin access required")
			return
		}

		var gate models.Gate
		if err := c.ShouldBindJSON(&gate); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		if err := gateRepo.Create(c.Request.Context(), &gate); err != nil {
			response.InternalError(c, "Failed to create gate")
			return
		}
		response.Created(c, "Gate created successfully", gate)
	}
}

func GetGateHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid gate ID", "id")
			return
		}
		gate, err := gateRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			response.InternalError(c, "Failed to fetch gate")
			return
		}
		if gate == nil {
			response.NotFound(c, "Gate not found")
			return
		}
		response.Success(c, "Gate fetched successfully", gate)
	}
}

func UpdateGateHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			response.Forbidden(c, "Admin access required")
			return
		}
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid gate ID", "id")
			return
		}
		gate, err := gateRepo.GetByID(c.Request.Context(), id)
		if err != nil || gate == nil {
			response.NotFound(c, "Gate not found")
			return
		}
		var updates models.Gate
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}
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
			response.InternalError(c, "Failed to update gate")
			return
		}
		response.Success(c, "Gate updated successfully", gate)
	}
}

func DeleteGateHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			response.Forbidden(c, "Admin access required")
			return
		}
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid gate ID", "id")
			return
		}
		if err := gateRepo.Delete(c.Request.Context(), id); err != nil {
			response.InternalError(c, "Failed to delete gate")
			return
		}
		response.NoContent(c)
	}
}

func PatchGateHandler(gateRepo repository.GateRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := middleware.GetUserRole(c)
		if role != "admin" {
			response.Forbidden(c, "Admin access required")
			return
		}
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid gate ID", "id")
			return
		}
		gate, err := gateRepo.GetByID(c.Request.Context(), id)
		if err != nil || gate == nil {
			response.NotFound(c, "Gate not found")
			return
		}

		var updates map[string]interface{}
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		// Apply allowed fields
		if name, ok := updates["gate_name"].(string); ok {
			gate.GateName = name
		}
		if location, ok := updates["location"].(string); ok {
			gate.Location = location
		}
		if desc, ok := updates["description"].(string); ok {
			gate.Description = desc
		}

		if err := gateRepo.Update(c.Request.Context(), gate); err != nil {
			response.InternalError(c, "Failed to update gate")
			return
		}
		response.Success(c, "Gate updated", gate)
	}
}