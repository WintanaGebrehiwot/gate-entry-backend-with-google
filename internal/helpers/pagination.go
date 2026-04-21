package helpers

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// PaginationParams holds parsed pagination query parameters
type PaginationParams struct {
	Page  int
	Limit int
}

// Default values
const (
	DefaultPage  = 1
	DefaultLimit = 20
	MaxLimit     = 100
)

// GetPagination extracts page and limit from query string
func GetPagination(c *gin.Context) PaginationParams {
	pageStr := c.DefaultQuery("page", strconv.Itoa(DefaultPage))
	limitStr := c.DefaultQuery("limit", strconv.Itoa(DefaultLimit))

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = DefaultPage
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	return PaginationParams{
		Page:  page,
		Limit: limit,
	}
}

// BuildPaginationMeta creates pagination metadata from total count and params
func BuildPaginationMeta(params PaginationParams, totalItems int) map[string]interface{} {
	totalPages := (totalItems + params.Limit - 1) / params.Limit
	return map[string]interface{}{
		"page":       params.Page,
		"limit":      params.Limit,
		"totalItems": totalItems,
		"totalPages": totalPages,
		"hasNext":    params.Page < totalPages,
		"hasPrev":    params.Page > 1,
	}
}