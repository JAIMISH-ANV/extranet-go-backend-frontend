# Enhanced Error Handling & Pagination Guide

## Overview

This document describes the robust error handling and pagination features implemented in the NSE Extranet File Browser application.

## Error Handling

### Backend Error Handling

#### 1. Custom Error Types (`internal/pkg/errors/errors.go`)

The application uses structured error types with the following error codes:

**Client Errors (4xx):**
- `BAD_REQUEST` - Invalid request parameters
- `UNAUTHORIZED` - Authentication required or invalid
- `FORBIDDEN` - Access denied
- `NOT_FOUND` - Resource not found
- `VALIDATION_ERROR` - Input validation failed
- `RATE_LIMIT_EXCEEDED` - Too many requests

**Server Errors (5xx):**
- `INTERNAL_ERROR` - Generic server error
- `SERVICE_UNAVAILABLE` - Service temporarily unavailable
- `DATABASE_ERROR` - Database operation failed
- `EXTERNAL_API_ERROR` - NSE Extranet API error
- `TOKEN_EXPIRED` - Authentication token expired
- `TOKEN_REFRESH_FAILED` - Token refresh operation failed

#### 2. Error Response Structure

All error responses follow this standardized format:

```json
{
  "status": "error",
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message",
    "details": "Additional technical details",
    "meta": {
      "key": "value"
    }
  },
  "request_id": "unique-request-id",
  "timestamp": "2025-11-04T15:30:00Z"
}
```

#### 3. Success Response Structure

Successful responses include:

```json
{
  "status": "success",
  "message": "Operation completed successfully",
  "data": { ... },
  "meta": {
    "total_files": 100,
    "outer": "common",
    "segment": "FO",
    "path": "Limit Files/"
  },
  "request_id": "unique-request-id",
  "timestamp": "2025-11-04T15:30:00Z"
}
```

#### 4. Error Wrapping

The application wraps external API errors with context:

```go
// Example: Wrapping NSE API errors
if err := fetchFromNSE(); err != nil {
    return errors.ExternalAPIError("Failed to fetch from NSE", err).
        WithDetails("NSE API returned status 500").
        WithMeta("url", apiURL)
}
```

### Frontend Error Handling

#### 1. Error State Management

The Redux store maintains detailed error information:

```javascript
{
  error: 'ERROR_CODE',
  errorDetails: {
    code: 'EXTERNAL_API_ERROR',
    message: 'Failed to fetch files from NSE Extranet',
    details: 'NSE API returned status 503',
    meta: {
      url: 'https://connect2nse.com/...',
      attempt: 3
    }
  }
}
```

#### 2. Error Display

- **MessageBar Component**: Shows concise error messages
- **ErrorDetails Modal**: Displays detailed error information
  - Error code
  - Full error message
  - Technical details
  - Additional metadata

#### 3. Error Recovery

The application implements automatic error recovery:

- Token expiration: Automatic refresh and retry
- Network errors: Retry with exponential backoff
- 404 errors: Navigate back to parent folder

## Pagination

### Backend Pagination

#### 1. Query Parameters

```
POST /api/v1/extranet/files
{
  "outer": "common",
  "segment": "FO",
  "path": "Limit Files/",
  "page": 1,
  "per_page": 50
}
```

#### 2. Paginated Response Structure

```json
{
  "status": "success",
  "message": "Files fetched successfully",
  "data": [ ... ],
  "pagination": {
    "current_page": 1,
    "per_page": 50,
    "total_items": 2327,
    "total_pages": 47,
    "has_next": true,
    "has_prev": false
  },
  "meta": {
    "outer": "common",
    "segment": "FO",
    "path": "Limit Files/"
  }
}
```

#### 3. Pagination Logic

- Default page size: 50 items
- Maximum page size: 1000 items
- Minimum page size: 1 item
- Server-side slicing for performance

### Frontend Pagination

#### 1. Pagination Component

Features:
- Page navigation (Previous/Next)
- Direct page number selection
- Smart page number display with ellipsis
- Items per page selector (25, 50, 100, 200)
- Current page indicator
- Total items counter

#### 2. Toggle Pagination

Users can enable/disable pagination via the config bar checkbox.

**Without Pagination:**
- All items loaded at once
- Faster for small datasets
- Better for ctrl+F search

**With Pagination:**
- Items loaded per page
- Better performance for large datasets
- Reduced initial load time

#### 3. Pagination State

The Redux store maintains:

```javascript
pagination: {
  currentPage: 1,
  perPage: 50,
  totalItems: 2327,
  totalPages: 47,
  hasNext: true,
  hasPrev: false
}
```

## Best Practices

### Error Handling

1. **Always include context**: Use `.WithDetails()` and `.WithMeta()` for debugging
2. **Log errors**: All errors are logged with structured logging
3. **User-friendly messages**: Show clear, actionable error messages to users
4. **Preserve error chain**: Use error wrapping to maintain full error context

### Pagination

1. **Default to reasonable page sizes**: 50 items provides good balance
2. **Respect user preferences**: Remember per-page selection
3. **Show progress**: Display "Page X of Y" information
4. **Smooth navigation**: Reset to page 1 when changing folders

## API Examples

### Fetching Files (No Pagination)

```bash
curl -X POST http://localhost:8080/api/v1/extranet/files \
  -H "Content-Type: application/json" \
  -d '{
    "outer": "common",
    "segment": "FO",
    "path": "Limit Files/"
  }'
```

### Fetching Files (With Pagination)

```bash
curl -X POST http://localhost:8080/api/v1/extranet/files \
  -H "Content-Type: application/json" \
  -d '{
    "outer": "common",
    "segment": "FO",
    "path": "Limit Files/",
    "page": 2,
    "per_page": 100
  }'
```

### Error Response Example

```json
{
  "status": "error",
  "error": {
    "code": "EXTERNAL_API_ERROR",
    "message": "Failed to fetch files from NSE Extranet",
    "details": "NSE API returned HTTP 503: Service temporarily unavailable"
  },
  "request_id": "20251104153045.142857",
  "timestamp": "2025-11-04T15:30:45+05:30"
}
```

## Testing Error Handling

### Test Invalid Request

```bash
curl -X POST http://localhost:8080/api/v1/extranet/files \
  -H "Content-Type: application/json" \
  -d '{
    "segment": "FO"
  }'
```

Expected: `VALIDATION_ERROR` with details about missing `outer` field

### Test Non-existent Path

```bash
curl -X POST http://localhost:8080/api/v1/extranet/files \
  -H "Content-Type: application/json" \
  -d '{
    "outer": "common",
    "segment": "FO",
    "path": "NonExistentFolder/"
  }'
```

Expected: `NOT_FOUND` or empty result with success status

## Performance Considerations

1. **Pagination reduces memory usage**: Large file lists are sliced server-side
2. **Error details are optional**: Only included when needed
3. **Structured logging**: Errors are logged once with full context
4. **Request IDs**: Track errors across distributed systems

## Future Enhancements

1. **Retry strategies**: Configurable retry policies
2. **Circuit breaker**: Prevent cascade failures
3. **Error aggregation**: Collect and analyze error patterns
4. **Cursor-based pagination**: For very large datasets
5. **Caching**: Cache frequently accessed pages

---

For more information, see:
- NSE Extranet API Documentation: https://nsearchives.nseindia.com/web/sites/default/files/inline-files/FAQ%20on%20Extranet%20API.pdf
- Application API Documentation: `backend/docs/API.md`
