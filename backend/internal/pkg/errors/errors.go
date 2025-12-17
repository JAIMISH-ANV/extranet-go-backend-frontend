package errors

import (
	"fmt"
	"net/http"
)

// ErrorCode represents application-specific error codes
type ErrorCode string

const (
	// Client errors (4xx)
	ErrCodeBadRequest        ErrorCode = "BAD_REQUEST"
	ErrCodeUnauthorized      ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden         ErrorCode = "FORBIDDEN"
	ErrCodeNotFound          ErrorCode = "NOT_FOUND"
	ErrCodeValidation        ErrorCode = "VALIDATION_ERROR"
	ErrCodeRateLimitExceeded ErrorCode = "RATE_LIMIT_EXCEEDED"

	// Server errors (5xx)
	ErrCodeInternal           ErrorCode = "INTERNAL_ERROR"
	ErrCodeServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"
	ErrCodeDatabaseError      ErrorCode = "DATABASE_ERROR"
	ErrCodeExternalAPIError   ErrorCode = "EXTERNAL_API_ERROR"
	ErrCodeTokenExpired       ErrorCode = "TOKEN_EXPIRED"
	ErrCodeTokenRefreshFailed ErrorCode = "TOKEN_REFRESH_FAILED"
)

// AppError represents a structured application error
type AppError struct {
	Code       ErrorCode              `json:"code"`
	Message    string                 `json:"message"`
	Details    string                 `json:"details,omitempty"`
	StatusCode int                    `json:"-"`
	Err        error                  `json:"-"`
	Meta       map[string]interface{} `json:"meta,omitempty"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (caused by: %v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Err
}

// WithDetails adds additional details to the error
func (e *AppError) WithDetails(details string) *AppError {
	e.Details = details
	return e
}

// WithMeta adds metadata to the error
func (e *AppError) WithMeta(key string, value interface{}) *AppError {
	if e.Meta == nil {
		e.Meta = make(map[string]interface{})
	}
	e.Meta[key] = value
	return e
}

// NewAppError creates a new application error
func NewAppError(code ErrorCode, message string, statusCode int, err error) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Err:        err,
	}
}

// Common error constructors

// BadRequest creates a 400 Bad Request error
func BadRequest(message string, err error) *AppError {
	return NewAppError(ErrCodeBadRequest, message, http.StatusBadRequest, err)
}

// Unauthorized creates a 401 Unauthorized error
func Unauthorized(message string, err error) *AppError {
	return NewAppError(ErrCodeUnauthorized, message, http.StatusUnauthorized, err)
}

// Forbidden creates a 403 Forbidden error
func Forbidden(message string, err error) *AppError {
	return NewAppError(ErrCodeForbidden, message, http.StatusForbidden, err)
}

// NotFound creates a 404 Not Found error
func NotFound(message string, err error) *AppError {
	return NewAppError(ErrCodeNotFound, message, http.StatusNotFound, err)
}

// ValidationError creates a validation error
func ValidationError(message string, err error) *AppError {
	return NewAppError(ErrCodeValidation, message, http.StatusBadRequest, err)
}

// InternalError creates a 500 Internal Server Error
func InternalError(message string, err error) *AppError {
	return NewAppError(ErrCodeInternal, message, http.StatusInternalServerError, err)
}

// ServiceUnavailable creates a 503 Service Unavailable error
func ServiceUnavailable(message string, err error) *AppError {
	return NewAppError(ErrCodeServiceUnavailable, message, http.StatusServiceUnavailable, err)
}

// DatabaseError creates a database error
func DatabaseError(message string, err error) *AppError {
	return NewAppError(ErrCodeDatabaseError, message, http.StatusInternalServerError, err)
}

// ExternalAPIError creates an external API error
func ExternalAPIError(message string, err error) *AppError {
	return NewAppError(ErrCodeExternalAPIError, message, http.StatusBadGateway, err)
}

// TokenExpiredError creates a token expired error
func TokenExpiredError(message string, err error) *AppError {
	return NewAppError(ErrCodeTokenExpired, message, http.StatusUnauthorized, err)
}

// TokenRefreshFailed creates a token refresh failed error
func TokenRefreshFailed(message string, err error) *AppError {
	return NewAppError(ErrCodeTokenRefreshFailed, message, http.StatusInternalServerError, err)
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) bool {
	_, ok := err.(*AppError)
	return ok
}

// GetAppError extracts AppError from error chain
func GetAppError(err error) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}
	return nil
}
