package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ErrorDetail represents the error object when success=false
type ErrorDetail struct {
	Code    string `json:"code"`
	Details string `json:"details"`
	Field   string `json:"field,omitempty"`
}

// PaginationMeta contains pagination information
type PaginationMeta struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	TotalItems int  `json:"totalItems"`
	TotalPages int  `json:"totalPages"`
	HasNext    bool `json:"hasNext"`
	HasPrev    bool `json:"hasPrev"`
}

// Meta contains metadata for the response
type Meta struct {
	Timestamp  string          `json:"timestamp"`
	RequestID  string          `json:"requestId"`
	Pagination *PaginationMeta `json:"pagination,omitempty"`
}

// ApiResponse is the standard envelope for all API responses
type ApiResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Error   *ErrorDetail `json:"error"`
	Meta    Meta         `json:"meta"`
}

// getRequestID extracts request ID from gin context (set by middleware)
func getRequestID(c *gin.Context) string {
	if reqID, exists := c.Get("requestID"); exists {
		if id, ok := reqID.(string); ok {
			return id
		}
	}
	return uuid.New().String() // fallback
}

// Success sends a successful response with data
func Success(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, ApiResponse{
		Success: true,
		Message: message,
		Data:    data,
		Error:   nil,
		Meta: Meta{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			RequestID: getRequestID(c),
		},
	})
}

// Created sends a 201 Created response
func Created(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusCreated, ApiResponse{
		Success: true,
		Message: message,
		Data:    data,
		Error:   nil,
		Meta: Meta{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			RequestID: getRequestID(c),
		},
	})
}

// NoContent sends a 204 No Content (no body)
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// PaginatedSuccess sends a successful paginated response
func PaginatedSuccess(c *gin.Context, message string, data interface{}, pagination PaginationMeta) {
	c.JSON(http.StatusOK, ApiResponse{
		Success: true,
		Message: message,
		Data:    data,
		Error:   nil,
		Meta: Meta{
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
			RequestID:  getRequestID(c),
			Pagination: &pagination,
		},
	})
}

// Error sends an error response with appropriate HTTP status
func Error(c *gin.Context, status int, message string, code string, details string, field string) {
	c.JSON(status, ApiResponse{
		Success: false,
		Message: message,
		Data:    nil,
		Error: &ErrorDetail{
			Code:    code,
			Details: details,
			Field:   field,
		},
		Meta: Meta{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			RequestID: getRequestID(c),
		},
	})
}

// ValidationError is a convenience for 400 validation errors
func ValidationError(c *gin.Context, message, field string) {
	Error(c, http.StatusBadRequest, message, "VALIDATION_ERROR", message, field)
}

// Unauthorized sends a 401 response
func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, message, "UNAUTHORIZED", message, "")
}

// Forbidden sends a 403 response
func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, message, "FORBIDDEN", message, "")
}

// NotFound sends a 404 response
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message, "NOT_FOUND", message, "")
}

// InternalError sends a 500 response
func InternalError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, message, "INTERNAL_ERROR", message, "")
}