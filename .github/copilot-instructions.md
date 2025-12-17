# Copilot Instructions for Extranet Go

## Project Overview
Go backend for NSE Extranet file management and BSE SFTP integration. Provides REST APIs for browsing/downloading files from NSE Extranet API and BSE SFTP server, with BhavCopy data processing.

## Architecture (3-Layer)
```
cmd/server/main.go     → Entry point, HTTP server setup, Swagger init
internal/api/          → HTTP handlers, routing, middleware (Gin framework)
internal/service/      → Business logic layer
internal/repository/   → Data access: SQL Server, Redis cache, external APIs
```

**Data Flow**: Handler → Service → Repository → External System (NSE API/SFTP/DB)

## Key Commands
```bash
# Run backend (from backend/ directory)
cd backend && go run ./cmd/server/main.go

# Run frontend
cd frontend && go run ./server.go

# Generate Swagger docs (after adding annotations)
swag init -g cmd/server/main.go -o docs

# Build
go build -o bin/extranet-server cmd/server/main.go
```

## Code Patterns

### Adding New API Endpoint
1. Define route in `internal/api/v1/routes.go`
2. Add handler in `internal/api/v1/handlers/handlers.go` with Swagger annotations
3. Add service method in `internal/service/services.go`
4. Add repository method in `internal/repository/`

### Request/Response Structure
```go
// Use structured error handling from internal/pkg/errors
RespondWithError(c, errors.ValidationError("message", err))
RespondWithError(c, errors.ExternalAPIError("message", err))

// Success responses
c.JSON(http.StatusOK, SuccessResponse{Status: "success", Data: data})
```

### Authentication Pattern
- SFTP and BhavCopy routes require auth via `middleware.Auth()`
- Supports Bearer token OR `api_type=scheduler|erp` query param
- Token verified against ERP system at `auth.erp_verify_url`

### External API Calls (NSE Extranet)
```go
// CRITICAL: Don't cancel context before reading response body
apiCtx, cancel := context.WithTimeout(context.Background(), apiTimeout)
resp, err := r.client.Do(req)
// DON'T call cancel() here - wait until after io.ReadAll(resp.Body)
defer cancel()  // Only after body is read
```

### Retry Logic Pattern
- Use exponential backoff: `retryDelay * (1 << attempt)`
- Handle token refresh on 401/403/803 responses
- Don't retry 404 errors

## Configuration
- Config file: `backend/configs/config.yaml`
- Config struct: `internal/config/config.go`
- Key settings: `server.host`, `server.port`, `extranet.timeout`, `extranet.max_retries`

## External Dependencies
| Service | Purpose | Config Key |
|---------|---------|------------|
| SQL Server | Token storage, BhavCopy data | `database.*` |
| Redis | Token caching | `redis.*` |
| NSE Extranet API | File listings/downloads | `extranet.base_url` |
| BSE SFTP | File browsing/downloads | `sftp.*` |
| ERP System | Token verification | `auth.erp_verify_url` |

## Common Issues & Solutions

### "context canceled" on API calls
The context is being cancelled before response body is read. Keep context alive until `io.ReadAll()` completes.

### Token refresh loops
NSE API returns 803 for token refresh needed. Handle in repository with retry logic.

### Timeout errors
NSE Extranet has variable response times (200ms to 2+ minutes). Use generous timeouts:
- `extranet.timeout`: 180s
- `server.write_timeout`: 600s

## File Conventions
- Handlers: `internal/api/v1/handlers/*.go`
- Routes: `internal/api/v1/routes.go`
- Services: `internal/service/services.go`
- Repositories: `internal/repository/*.go` (one per domain)
- Config: `internal/config/config.go` + `configs/config.yaml`
