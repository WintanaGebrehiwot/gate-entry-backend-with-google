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

// ListVisitorsHandler godoc
// @Summary      List visitors (guard/admin only)
// @Description  Returns a paginated list of visitors; can filter to only blacklisted visitors
// @Tags         visitors
// @Produce      json
// @Param        page         query     int     false  "Page number"              default(1)
// @Param        limit        query     int     false  "Items per page"           default(20)
// @Param        blacklisted  query     bool    false  "Filter blacklisted only"
// @Success      200          {object}  response.ApiResponse{data=[]models.Visitor}
// @Failure      500          {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visitors [get]
func ListVisitorsHandler(visitorRepo repository.VisitorRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		blacklisted := c.Query("blacklisted")

		var visitors []models.Visitor
		var total int64
		var err error

		if blacklisted == "true" {
			// Note: you may want to add ListBlacklistedWithCount to VisitorRepository
			visitors, err = visitorRepo.ListBlacklisted(c.Request.Context(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
			total = int64(len(visitors)) // fallback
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

		response.PaginatedSuccess(c, "Visitors fetched", visitors, paginationMeta)
	}
}

// CreateVisitorHandler godoc
// @Summary      Register a new visitor (guard/admin only)
// @Tags         visitors
// @Accept       json
// @Produce      json
// @Param        request  body      models.Visitor  true  "Visitor details"
// @Success      201      {object}  response.ApiResponse{data=models.Visitor}
// @Failure      400      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visitors [post]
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
		response.Created(c, "Visitor created", visitor)
	}
}

// GetVisitorHandler godoc
// @Summary      Get visitor by ID (guard/admin only)
// @Tags         visitors
// @Produce      json
// @Param        id   path      string  true  "Visitor ID"
// @Success      200  {object}  response.ApiResponse{data=models.Visitor}
// @Failure      400  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visitors/{id} [get]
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
		response.Success(c, "Visitor fetched", visitor)
	}
}

// UpdateVisitorHandler godoc
// @Summary      Full update of a visitor (guard/admin only)
// @Tags         visitors
// @Accept       json
// @Produce      json
// @Param        id       path      string          true  "Visitor ID"
// @Param        request  body      models.Visitor  true  "Visitor fields to update"
// @Success      200      {object}  response.ApiResponse{data=models.Visitor}
// @Failure      400      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visitors/{id} [put]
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
		response.Success(c, "Visitor updated", visitor)
	}
}

// PatchVisitorHandler godoc
// @Summary      Partial update of a visitor (guard/admin only)
// @Description  Updates only the provided fields; blacklist status cannot be changed here (use blacklist endpoint)
// @Tags         visitors
// @Accept       json
// @Produce      json
// @Param        id       path      string  true  "Visitor ID"
// @Param        request  body      object  true  "Fields to update (e.g., full_name, phone_number, email, company_name, id_card_number)"
// @Success      200      {object}  response.ApiResponse{data=models.Visitor}
// @Failure      400      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visitors/{id} [patch]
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

		// Prevent modifying blacklist status via PATCH
		delete(updates, "is_blacklisted")
		delete(updates, "blacklist_reason")

		if err := visitorRepo.UpdateFields(c.Request.Context(), id, updates); err != nil {
			response.InternalError(c, "Failed to update visitor")
			return
		}

		updatedVisitor, _ := visitorRepo.GetByID(c.Request.Context(), id)
		response.Success(c, "Visitor updated", updatedVisitor)
	}
}

// BlacklistVisitorHandler godoc
// @Summary      Blacklist a visitor (admin/security_manager only)
// @Description  Marks a visitor as blacklisted with a reason and logs the action
// @Tags         visitors
// @Accept       json
// @Produce      json
// @Param        id       path      string  true  "Visitor ID"
// @Param        request  body      object{reason=string}  true  "Blacklist reason"
// @Success      200      {object}  response.ApiResponse{data=models.Visitor}
// @Failure      400      {object}  response.ApiResponse
// @Failure      403      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visitors/{id}/blacklist [post]
func BlacklistVisitorHandler(visitorRepo repository.VisitorRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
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

		response.Success(c, "Visitor blacklisted", visitor)
	}
}