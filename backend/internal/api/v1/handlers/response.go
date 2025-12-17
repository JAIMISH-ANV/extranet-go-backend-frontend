package handlers

import (
	"extranet-go/internal/pkg/errors"
	"net/http"
	"reflect"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Status    string       `json:"status"`
	Error     ErrorDetails `json:"error"`
	RequestID string       `json:"request_id,omitempty"`
	Timestamp string       `json:"timestamp,omitempty"`
}

// ErrorDetails contains detailed error information
type ErrorDetails struct {
	Code    errors.ErrorCode       `json:"code"`
	Message string                 `json:"message"`
	Details string                 `json:"details,omitempty"`
	Meta    map[string]interface{} `json:"meta,omitempty"`
}

// SuccessResponse represents a standardized success response
type SuccessResponse struct {
	Status    string                 `json:"status"`
	Message   string                 `json:"message"`
	Data      interface{}            `json:"data,omitempty"`
	Meta      map[string]interface{} `json:"meta,omitempty"`
	RequestID string                 `json:"request_id,omitempty"`
	Timestamp string                 `json:"timestamp,omitempty"`
}

// PaginatedResponse represents a paginated response
type PaginatedResponse struct {
	Status     string                 `json:"status"`
	Message    string                 `json:"message"`
	Data       interface{}            `json:"data"`
	Pagination PaginationMeta         `json:"pagination"`
	Meta       map[string]interface{} `json:"meta,omitempty"`
	RequestID  string                 `json:"request_id,omitempty"`
	Timestamp  string                 `json:"timestamp,omitempty"`
}

// PaginationMeta contains pagination metadata
type PaginationMeta struct {
	CurrentPage int  `json:"current_page"`
	PerPage     int  `json:"per_page"`
	TotalItems  int  `json:"total_items"`
	TotalPages  int  `json:"total_pages"`
	HasNext     bool `json:"has_next"`
	HasPrev     bool `json:"has_prev"`
}

// RespondWithError sends an error response
func RespondWithError(c *gin.Context, err error) {
	requestID, _ := c.Get("request_id")
	timestamp := getCurrentTimestamp()

	// Check if it's an AppError
	if appErr := errors.GetAppError(err); appErr != nil {
		c.JSON(appErr.StatusCode, ErrorResponse{
			Status: "error",
			Error: ErrorDetails{
				Code:    appErr.Code,
				Message: appErr.Message,
				Details: appErr.Details,
				Meta:    appErr.Meta,
			},
			RequestID: requestID.(string),
			Timestamp: timestamp,
		})
		return
	}

	// Fallback to generic internal error
	c.JSON(http.StatusInternalServerError, ErrorResponse{
		Status: "error",
		Error: ErrorDetails{
			Code:    errors.ErrCodeInternal,
			Message: "An unexpected error occurred",
			Details: err.Error(),
		},
		RequestID: requestID.(string),
		Timestamp: timestamp,
	})
}

// RespondWithSuccess sends a success response
func RespondWithSuccess(c *gin.Context, statusCode int, message string, data interface{}) {
	requestID, _ := c.Get("request_id")
	timestamp := getCurrentTimestamp()

	c.JSON(statusCode, SuccessResponse{
		Status:    "success",
		Message:   message,
		Data:      data,
		RequestID: requestID.(string),
		Timestamp: timestamp,
	})
}

// RespondWithPagination sends a paginated response
func RespondWithPagination(c *gin.Context, message string, data interface{}, pagination PaginationMeta, meta map[string]interface{}) {
	requestID, _ := c.Get("request_id")
	timestamp := getCurrentTimestamp()

	c.JSON(http.StatusOK, PaginatedResponse{
		Status:     "success",
		Message:    message,
		Data:       data,
		Pagination: pagination,
		Meta:       meta,
		RequestID:  requestID.(string),
		Timestamp:  timestamp,
	})
}

// getCurrentTimestamp returns current ISO 8601 timestamp
func getCurrentTimestamp() string {
	return time.Now().Format(time.RFC3339)
}

// ParsePaginationParams extracts pagination parameters from query string
func ParsePaginationParams(c *gin.Context) (page, perPage int) {
	page = 1
	perPage = 50 // default per page

	if p, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil && p > 0 {
		page = p
	}

	if pp, err := strconv.Atoi(c.DefaultQuery("per_page", "50")); err == nil && pp > 0 && pp <= 1000 {
		perPage = pp
	}

	return page, perPage
}

// CalculatePagination calculates pagination metadata
func CalculatePagination(totalItems, currentPage, perPage int) PaginationMeta {
	totalPages := (totalItems + perPage - 1) / perPage
	if totalPages < 1 {
		totalPages = 1
	}

	return PaginationMeta{
		CurrentPage: currentPage,
		PerPage:     perPage,
		TotalItems:  totalItems,
		TotalPages:  totalPages,
		HasNext:     currentPage < totalPages,
		HasPrev:     currentPage > 1,
	}
}

// PaginateSlice returns a paginated slice
func PaginateSlice(items interface{}, page, perPage int) (interface{}, PaginationMeta) {
	// Use reflection to handle any slice type
	v := reflect.ValueOf(items)
	if v.Kind() != reflect.Slice {
		return items, PaginationMeta{}
	}

	totalItems := v.Len()
	pagination := CalculatePagination(totalItems, page, perPage)

	start := (page - 1) * perPage
	if start >= totalItems {
		// Return empty slice of same type
		return reflect.MakeSlice(v.Type(), 0, 0).Interface(), pagination
	}

	end := start + perPage
	if end > totalItems {
		end = totalItems
	}

	return v.Slice(start, end).Interface(), pagination
}
