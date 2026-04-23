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

func ListVisitorsHandler(visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		blacklisted := c.Query("blacklisted")

		var visitors []models.Visitor
		var total int64
		var err error

		if blacklisted == "true" {
			// Note: You may want to add ListBlacklistedWithCount to repository
			visitors, err = visitorRepo.ListBlacklisted(c.Request.Context(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
			total = int64(len(visitors)) // fallback until proper count is implemented
		} else {
			visitors, total, err = visitorRepo.ListWithCount(c.Request.Context(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
		}

		if err != nil {
			response.InternalError(c, "Failed to fetch visitors")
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

		response.PaginatedSuccess(c, "Visitors fetched successfully", visitors, paginationMeta)
	}
}

func CreateVisitorHandler(visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var visitor models.Visitor
		if err := c.ShouldBindJSON(&visitor); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}
		if err := visitorRepo.Create(c.Request.Context(), &visitor); err != nil {
			response.InternalError(c, "Failed to create visitor")
			return
		}
		response.Created(c, "Visitor created successfully", visitor)
	}
}

func GetVisitorHandler(visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid visitor ID", "id")
			return
		}
		visitor, err := visitorRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			response.InternalError(c, "Failed to fetch visitor")
			return
		}
		if visitor == nil {
			response.NotFound(c, "Visitor not found")
			return
		}
		response.Success(c, "Visitor fetched successfully", visitor)
	}
}

func UpdateVisitorHandler(visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid visitor ID", "id")
			return
		}
		visitor, err := visitorRepo.GetByID(c.Request.Context(), id)
		if err != nil || visitor == nil {
			response.NotFound(c, "Visitor not found")
			return
		}
		var updates models.Visitor
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}
		visitor.FullName = updates.FullName
		visitor.PhoneNumber = updates.PhoneNumber
		visitor.Email = updates.Email
		visitor.CompanyName = updates.CompanyName
		visitor.IDCardNumber = updates.IDCardNumber

		if err := visitorRepo.Update(c.Request.Context(), visitor); err != nil {
			response.InternalError(c, "Failed to update visitor")
			return
		}
		response.Success(c, "Visitor updated successfully", visitor)
	}
}

// PatchVisitorHandler allows partial updates
func PatchVisitorHandler(visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid visitor ID", "id")
			return
		}
		visitor, err := visitorRepo.GetByID(c.Request.Context(), id)
		if err != nil || visitor == nil {
			response.NotFound(c, "Visitor not found")
			return
		}

		var updates map[string]interface{}
		if err := c.ShouldBindJSON(&updates); err != nil {
			response.ValidationError(c, err.Error(), "")
			return
		}

		// Prevent modifying blacklist status via PATCH (use dedicated endpoint)
		delete(updates, "is_blacklisted")
		delete(updates, "blacklist_reason")

		if err := visitorRepo.UpdateFields(c.Request.Context(), id, updates); err != nil {
			response.InternalError(c, "Failed to update visitor")
			return
		}

		updatedVisitor, _ := visitorRepo.GetByID(c.Request.Context(), id)
		response.Success(c, "Visitor updated successfully", updatedVisitor)
	}
}

func BlacklistVisitorHandler(visitorRepo repository.VisitorRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Note: Middleware already ensures only admin/security_manager can reach this.
		// The internal check can remain as defense in depth or be removed.
		role, _ := middleware.GetUserRole(c)
		if role != "admin" && role != "security_manager" {
			response.Forbidden(c, "Insufficient permissions")
			return
		}
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid visitor ID", "id")
			return
		}
		visitor, err := visitorRepo.GetByID(c.Request.Context(), id)
		if err != nil || visitor == nil {
			response.NotFound(c, "Visitor not found")
			return
		}

		var req struct {
			Reason string `json:"reason" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "reason")
			return
		}

		visitor.IsBlacklisted = true
		visitor.BlacklistReason = req.Reason
		if err := visitorRepo.Update(c.Request.Context(), visitor); err != nil {
			response.InternalError(c, "Failed to blacklist visitor")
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

		response.Success(c, "Visitor blacklisted successfully", visitor)
	}
}