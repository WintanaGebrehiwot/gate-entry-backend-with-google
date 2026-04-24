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

// ListVisitsHandler godoc
// @Summary      List visits (guard/admin only)
// @Description  Returns a paginated list of visits, optionally filtered by visitor ID or status
// @Tags         visits
// @Produce      json
// @Param        page        query     int     false  "Page number"           default(1)
// @Param        limit       query     int     false  "Items per page"        default(20)
// @Param        visitor_id  query     string  false  "Filter by visitor ID"
// @Param        status      query     string  false  "Filter by status"
// @Success      200         {object}  response.ApiResponse{data=[]models.Visit}
// @Failure      400         {object}  response.ApiResponse
// @Failure      500         {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visits [get]
func ListVisitsHandler(visitRepo repository.VisitRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		pagination := helpers.GetPagination(c)
		visitorIDStr := c.Query("visitor_id")
		status := c.Query("status")

		var visits []models.Visit
		var total int64
		var err error

		if visitorIDStr != "" {
			visitorID, errParse := uuid.Parse(visitorIDStr)
			if errParse != nil {
				response.ValidationError(c, "Invalid visitor_id", "visitor_id")
				return
			}
			visits, total, err = visitRepo.ListByVisitorWithCount(c.Request.Context(), visitorID, pagination.Limit, (pagination.Page-1)*pagination.Limit)
		} else if status != "" {
			visits, total, err = visitRepo.ListByStatusWithCount(c.Request.Context(), status, pagination.Limit, (pagination.Page-1)*pagination.Limit)
		} else {
			visits, total, err = visitRepo.ListWithCount(c.Request.Context(), pagination.Limit, (pagination.Page-1)*pagination.Limit)
		}

		if err != nil {
			response.InternalError(c, "Failed to fetch visits")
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

		response.PaginatedSuccess(c, "Visits fetched", visits, paginationMeta)
	}
}

// CreateVisitHandler godoc
// @Summary      Create a new visit (guard/admin only)
// @Description  Registers a visit for a visitor, validates blacklist status, and sets active status
// @Tags         visits
// @Accept       json
// @Produce      json
// @Param        request  body      models.Visit  true  "Visit details"
// @Success      201      {object}  response.ApiResponse{data=models.Visit}
// @Failure      400      {object}  response.ApiResponse
// @Failure      403      {object}  response.ApiResponse
// @Failure      500      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visits [post]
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

		// TODO: send QR/PIN notification asynchronously

		response.Created(c, "Visit created", visit)
	}
}

// GetVisitHandler godoc
// @Summary      Get visit by ID (guard/admin only)
// @Tags         visits
// @Produce      json
// @Param        id   path      string  true  "Visit ID"
// @Success      200  {object}  response.ApiResponse{data=models.Visit}
// @Failure      400  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visits/{id} [get]
func GetVisitHandler(visitRepo repository.VisitRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid visit ID", "id")
			return
		}
		visit, err := visitRepo.GetByID(c.Request.Context(), id)
		if err != nil || visit == nil {
			response.NotFound(c, "Visit not found")
			return
		}
		response.Success(c, "Visit fetched", visit)
	}
}

// SendVisitCredentialsHandler godoc
// @Summary      Resend QR/PIN credentials (guard/admin only)
// @Description  Triggers a resend of the access credentials (QR token or PIN) to the visitor
// @Tags         visits
// @Produce      json
// @Param        id   path      string  true  "Visit ID"
// @Success      200  {object}  response.ApiResponse
// @Failure      400  {object}  response.ApiResponse
// @Failure      404  {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visits/{id}/send-credentials [post]
func SendVisitCredentialsHandler(visitRepo repository.VisitRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid visit ID", "id")
			return
		}
		visit, err := visitRepo.GetByID(c.Request.Context(), id)
		if err != nil || visit == nil {
			response.NotFound(c, "Visit not found")
			return
		}
		// TODO: actual notification service
		response.Success(c, "Credentials resent", gin.H{"visit_id": visit.ID})
	}
}

// ExtendVisitHandler godoc
// @Summary      Extend visit validity (guard/admin only)
// @Description  Updates the valid_until date of an active visit and logs the action
// @Tags         visits
// @Accept       json
// @Produce      json
// @Param        id       path      string  true  "Visit ID"
// @Param        request  body      object{new_valid_until=string}  true  "New expiry date (RFC3339 format)"
// @Success      200      {object}  response.ApiResponse{data=models.Visit}
// @Failure      400      {object}  response.ApiResponse
// @Failure      404      {object}  response.ApiResponse
// @Security     BearerAuth
// @Router       /api/v1/visits/{id}/extend [patch]
func ExtendVisitHandler(visitRepo repository.VisitRepository, auditRepo repository.AuditLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.ValidationError(c, "Invalid visit ID", "id")
			return
		}
		var req struct {
			NewValidUntil time.Time `json:"new_valid_until" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ValidationError(c, err.Error(), "new_valid_until")
			return
		}

		visit, err := visitRepo.GetByID(c.Request.Context(), id)
		if err != nil || visit == nil {
			response.NotFound(c, "Visit not found")
			return
		}
		if visit.Status != "active" {
			response.ValidationError(c, "Visit is not active", "status")
			return
		}
		if req.NewValidUntil.Before(time.Now()) {
			response.ValidationError(c, "New expiry must be in future", "new_valid_until")
			return
		}

		visit.ValidUntil = req.NewValidUntil
		if err := visitRepo.Update(c.Request.Context(), visit); err != nil {
			response.InternalError(c, "Failed to extend visit")
			return
		}

		actorIDStr, ok := middleware.GetUserID(c)
		if !ok {
			response.Unauthorized(c, "Authentication required")
			return
		}
		actorID, err := uuid.Parse(actorIDStr)
		if err != nil {
			response.InternalError(c, "Invalid user ID")
			return
		}
		auditRepo.Create(c.Request.Context(), &models.AuditLog{
			ActorID:    &actorID,
			Action:     "extend_visit",
			TargetType: "visit",
			TargetID:   &visit.ID,
			Details:    models.JSONB{"new_valid_until": req.NewValidUntil},
		})

		response.Success(c, "Visit extended", visit)
	}
}