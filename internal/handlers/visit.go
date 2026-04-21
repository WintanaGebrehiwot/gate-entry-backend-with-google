package handlers

import (
	"time"

	"gate_entry/internal/helpers"
	"gate_entry/internal/models"
	"gate_entry/internal/repository"
	"gate_entry/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ListVisitsHandler(visitRepo repository.VisitRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		visitorIDStr := c.Query("visitor_id")

		var visits []models.Visit
		var err error

		if visitorIDStr != "" {
			visitorID, err := uuid.Parse(visitorIDStr)
			if err != nil {
				response.ValidationError(c, "Invalid visitor_id", "visitor_id")
				return
			}
			visits, err = visitRepo.GetByVisitor(c.Request.Context(), visitorID, pagination.Limit, (pagination.Page-1)*pagination.Limit)
		} else {
			response.ValidationError(c, "visitor_id query parameter required", "visitor_id")
			return
		}

		if err != nil {
			response.InternalError(c, "Failed to fetch visits")
			return
		}

		total := len(visits) // placeholder
		metaMap := helpers.BuildPaginationMeta(pagination, total)
		paginationMeta := response.PaginationMeta{
			Page:       metaMap["page"].(int),
			Limit:      metaMap["limit"].(int),
			TotalItems: metaMap["totalItems"].(int),
			TotalPages: metaMap["totalPages"].(int),
			HasNext:    metaMap["hasNext"].(bool),
			HasPrev:    metaMap["hasPrev"].(bool),
		}

		response.PaginatedSuccess(c, "Visits fetched successfully", visits, paginationMeta)
	}
}

func CreateVisitHandler(visitRepo repository.VisitRepository, visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var visit models.Visit
		if err := c.ShouldBindJSON(&visit); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		visitor, err := visitorRepo.GetByID(c.Request.Context(), visit.VisitorID)
		if err != nil || visitor == nil {
			response.ValidationError(c, "Visitor not found", "visitor_id")
			return
		}
		if visitor.IsBlacklisted {
			response.Forbidden(c, "Visitor is blacklisted")
			return
		}
		if visit.ValidFrom.IsZero() || visit.ValidUntil.IsZero() {
			response.ValidationError(c, "valid_from and valid_until are required", "")
			return
		}
		if visit.ValidUntil.Before(visit.ValidFrom) {
			response.ValidationError(c, "valid_until must be after valid_from", "valid_until")
			return
		}
		if visit.Status == "" {
			visit.Status = "active"
		}
		visit.CreatedAt = time.Now()

		if err := visitRepo.Create(c.Request.Context(), &visit); err != nil {
			response.InternalError(c, "Failed to create visit")
			return
		}
		response.Created(c, "Visit created successfully", visit)
	}
}

func GetVisitHandler(visitRepo repository.VisitRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid visit ID", "id")
			return
		}
		visit, err := visitRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			response.InternalError(c, "Failed to fetch visit")
			return
		}
		if visit == nil {
			response.NotFound(c, "Visit not found")
			return
		}
		response.Success(c, "Visit fetched successfully", visit)
	}
}