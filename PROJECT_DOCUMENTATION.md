# 📚 Extranet Go - Complete Project Documentation

## Table of Contents
1. [Project Overview](#1-project-overview)
2. [System Architecture](#2-system-architecture)
3. [Project Structure](#3-project-structure)
4. [Request Lifecycle](#4-request-lifecycle)
5. [Core Components Deep Dive](#5-core-components-deep-dive)
6. [External Integrations](#6-external-integrations)
7. [Authentication Flow](#7-authentication-flow)
8. [API Reference](#8-api-reference)
9. [Configuration Guide](#9-configuration-guide)
10. [Running the Project](#10-running-the-project)
11. [Common Issues & Solutions](#11-common-issues--solutions)
12. [Development Guide](#12-development-guide)

---

## 1. Project Overview

### What is this project?
**Extranet Go** is a high-performance Go backend application that provides REST APIs for:
- 📂 **NSE Extranet Integration**: Browse and download files from National Stock Exchange (NSE) Extranet API
- 📁 **BSE SFTP Integration**: Browse and download files from Bombay Stock Exchange (BSE) SFTP server
- 📊 **BhavCopy Processing**: Process and store daily stock market data (BhavCopy)

### Why was it built?
This system allows financial institutions to:
1. Access regulatory files from NSE/BSE exchanges
2. Download market data files automatically
3. Process BhavCopy data for trading systems
4. Integrate with ERP systems for authentication

### Technology Stack
| Component | Technology |
|-----------|------------|
| Backend Language | Go 1.25.1 |
| Web Framework | Gin |
| Database | SQL Server 2019 |
| Cache | Redis 6.0 |
| API Documentation | Swagger (swaggo) |
| External APIs | NSE Extranet REST API |
| File Transfer | SFTP (SSH) |

---

## 2. System Architecture

### High-Level Architecture Diagram
```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              CLIENT LAYER                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐         │
│  │   Web Browser   │    │     Postman     │    │   ERP System    │         │
│  │  (Frontend UI)  │    │   (API Testing) │    │   (Scheduler)   │         │
│  └────────┬────────┘    └────────┬────────┘    └────────┬────────┘         │
│           │                      │                      │                   │
│           └──────────────────────┼──────────────────────┘                   │
│                                  │                                          │
│                          HTTP Requests                                      │
│                                  ▼                                          │
├─────────────────────────────────────────────────────────────────────────────┤
│                             GO BACKEND                                       │
│  ┌───────────────────────────────────────────────────────────────────────┐  │
│  │                         API LAYER (Gin Framework)                      │  │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  │  │
│  │  │  Middleware │  │   Routes    │  │  Handlers   │  │   Swagger   │  │  │
│  │  │ (Auth/CORS) │  │  (v1/api)   │  │ (handlers/) │  │   (/docs)   │  │  │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘  │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
│                                  │                                          │
│                                  ▼                                          │
│  ┌───────────────────────────────────────────────────────────────────────┐  │
│  │                         SERVICE LAYER                                  │  │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  │  │
│  │  │AuthService  │  │ExtranetSvc  │  │ SFTPService │  │BhavCopySvc  │  │  │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘  │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
│                                  │                                          │
│                                  ▼                                          │
│  ┌───────────────────────────────────────────────────────────────────────┐  │
│  │                       REPOSITORY LAYER                                 │  │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  │  │
│  │  │  AuthRepo   │  │ExtranetRepo │  │  SFTPRepo   │  │BhavCopyRepo │  │  │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘  │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
│                                  │                                          │
└──────────────────────────────────┼──────────────────────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                          EXTERNAL SYSTEMS                                    │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │ SQL Server  │  │    Redis    │  │NSE Extranet │  │  BSE SFTP   │        │
│  │  (Database) │  │   (Cache)   │  │    (API)    │  │  (Server)   │        │
│  │192.168.102. │  │192.168.119. │  │connect2nse  │  │43.228.178.  │        │
│  │   125:1433  │  │  197:6379   │  │   .com      │  │   14:3313   │        │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘        │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 3-Layer Architecture Pattern
```
┌────────────────────────────────────────────────────────────────┐
│                    API LAYER (Presentation)                     │
│  • Handles HTTP requests/responses                              │
│  • Request validation                                           │
│  • Authentication middleware                                    │
│  • Error formatting                                             │
│  Files: internal/api/, internal/middleware/                     │
├────────────────────────────────────────────────────────────────┤
│                    SERVICE LAYER (Business Logic)               │
│  • Business rules and logic                                     │
│  • Data transformation                                          │
│  • Orchestrates repository calls                                │
│  Files: internal/service/                                       │
├────────────────────────────────────────────────────────────────┤
│                    REPOSITORY LAYER (Data Access)               │
│  • Database operations                                          │
│  • External API calls                                           │
│  • Caching logic                                                │
│  Files: internal/repository/                                    │
└────────────────────────────────────────────────────────────────┘
```

---

## 3. Project Structure

### Directory Tree with Explanations
```
extranet_go/
│
├── backend/                          # 🔧 MAIN BACKEND APPLICATION
│   │
│   ├── cmd/                          # 📦 Entry points (main packages)
│   │   ├── server/
│   │   │   └── main.go              # HTTP server entry point
│   │   └── migration/
│   │       └── main.go              # Database migration tool
│   │
│   ├── configs/                      # ⚙️ Configuration files
│   │   ├── config.yaml              # Main configuration (ACTIVE)
│   │   ├── config.example.yaml      # Template for new setups
│   │   ├── config.dev.yaml          # Development overrides
│   │   └── config.test.yaml         # Test environment config
│   │
│   ├── internal/                     # 🔒 Private application code
│   │   │
│   │   ├── api/                      # HTTP API layer
│   │   │   ├── server.go            # Router setup, middleware chain
│   │   │   └── v1/                  # API version 1
│   │   │       ├── routes.go        # Route definitions
│   │   │       └── handlers/
│   │   │           ├── handlers.go  # Request handlers
│   │   │           └── response.go  # Response helpers
│   │   │
│   │   ├── service/                  # Business logic layer
│   │   │   └── services.go          # All service implementations
│   │   │
│   │   ├── repository/               # Data access layer
│   │   │   ├── repository.go        # Repository interfaces
│   │   │   ├── extranet.go          # NSE Extranet API client
│   │   │   ├── sftp.go              # SFTP client with connection pool
│   │   │   ├── auth.go              # ERP authentication client
│   │   │   └── health.go            # Health check queries
│   │   │
│   │   ├── config/                   # Configuration structs
│   │   │   └── config.go            # Config loading with Viper
│   │   │
│   │   ├── middleware/               # HTTP middleware
│   │   │   └── middleware.go        # Auth, CORS, Logging, RateLimit
│   │   │
│   │   └── pkg/                      # Internal utilities
│   │       ├── errors/
│   │       │   └── errors.go        # Custom error types
│   │       └── logger/
│   │           └── logger.go        # Structured logging (Zap)
│   │
│   ├── docs/                         # 📖 Generated Swagger docs
│   │   ├── docs.go
│   │   ├── swagger.json
│   │   └── swagger.yaml
│   │
│   ├── postman/                      # 🧪 API testing
│   │   ├── Extranet_Go_API_Collection.json
│   │   └── Extranet_Go_Development.postman_environment.json
│   │
│   ├── logs/                         # 📝 Application logs
│   │   └── app.log
│   │
│   ├── bin/                          # 🎯 Compiled binaries
│   │   └── extranet-server.exe
│   │
│   ├── go.mod                        # Go module definition
│   └── go.sum                        # Dependency checksums
│
├── frontend/                         # 🌐 FRONTEND APPLICATION
│   ├── server.go                    # Simple Go static file server
│   ├── index.html                   # Vanilla JS file browser UI
│   └── frontend-react/              # React-based UI (alternative)
│       ├── src/
│       │   ├── App.js
│       │   ├── components/
│       │   └── store/
│       └── package.json
│
├── .github/
│   └── copilot-instructions.md      # AI coding agent instructions
│
└── PROJECT_DOCUMENTATION.md          # This file!
```

---

## 4. Request Lifecycle

### Complete Request Flow (Example: List NSE Files)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ STEP 1: CLIENT REQUEST                                                       │
│ POST http://192.168.119.188:8085/api/v1/extranet/files                       │
│ Body: {"outer": "common", "segment": "CM", "path": ""}                       │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│ STEP 2: MIDDLEWARE CHAIN (internal/api/server.go)                            │
│                                                                              │
│   ┌──────────────┐   ┌──────────────┐   ┌──────────────┐   ┌──────────────┐ │
│   │   Recovery   │ → │  RequestID   │ → │   Logger     │ → │    CORS      │ │
│   │  (Panic)     │   │ (UUID)       │   │ (Zap)        │   │  (Headers)   │ │
│   └──────────────┘   └──────────────┘   └──────────────┘   └──────────────┘ │
│                                                                              │
│   ┌──────────────┐   ┌──────────────┐                                        │
│   │  Security    │ → │  RateLimit   │ → HANDLER                              │
│   │  Headers     │   │ (100/min)    │                                        │
│   └──────────────┘   └──────────────┘                                        │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│ STEP 3: HANDLER (internal/api/v1/handlers/handlers.go)                       │
│                                                                              │
│   func (h *Handlers) ListExtranetFiles(c *gin.Context) {                     │
│       // 1. Parse & validate request body                                    │
│       var req ListFilesRequest                                               │
│       c.ShouldBindJSON(&req) // {"outer": "common", "segment": "CM"}         │
│                                                                              │
│       // 2. Call service layer                                               │
│       files, err := h.services.Extranet.ListFiles(ctx, req.Outer, ...)       │
│                                                                              │
│       // 3. Return response                                                  │
│       c.JSON(200, SuccessResponse{Data: files})                              │
│   }                                                                          │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│ STEP 4: SERVICE (internal/service/services.go)                               │
│                                                                              │
│   func (s *ExtranetService) ListFiles(...) ([]FileInfo, error) {             │
│       // 1. Call repository to get raw data                                  │
│       rawFiles, err := s.repos.Extranet.ListFiles(ctx, outer, segment, path) │
│                                                                              │
│       // 2. Transform data (convert to FileInfo structs)                     │
│       files := make([]FileInfo, 0)                                           │
│       for _, raw := range rawFiles {                                         │
│           file := FileInfo{Name: raw["name"], ...}                           │
│           files = append(files, file)                                        │
│       }                                                                      │
│                                                                              │
│       // 3. Sort by date (newest first)                                      │
│       sort.Slice(files, ...)                                                 │
│                                                                              │
│       return files, nil                                                      │
│   }                                                                          │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│ STEP 5: REPOSITORY (internal/repository/extranet.go)                         │
│                                                                              │
│   func (r *extranetRepository) ListFiles(...) ([]interface{}, error) {       │
│                                                                              │
│       // 1. GET TOKEN (with caching)                                         │
│       ┌─────────────────────────────────────────────────────────────────┐   │
│       │  Check Redis Cache → Check SQL Server → Login to NSE API        │   │
│       │       ↓ (miss)           ↓ (miss)           ↓                   │   │
│       │  extranet:token     tbl_zInfo_Credential   POST /login/2.0      │   │
│       └─────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│       // 2. CALL NSE API (with retry logic)                                  │
│       ┌─────────────────────────────────────────────────────────────────┐   │
│       │  for attempt := 0; attempt < 3; attempt++ {                      │   │
│       │      resp, err := client.Do(req)  // GET /common/content/2.0     │   │
│       │      if err != nil {                                             │   │
│       │          time.Sleep(retryDelay * 2^attempt)  // Exponential      │   │
│       │          continue                                                │   │
│       │      }                                                           │   │
│       │      if resp.StatusCode == 401/403/803 {                         │   │
│       │          token = RefreshToken()  // Get new token                │   │
│       │          continue                                                │   │
│       │      }                                                           │   │
│       │  }                                                               │   │
│       └─────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│       // 3. Parse JSON response                                              │
│       json.Unmarshal(bodyBytes, &response)                                   │
│       return response.Data, nil                                              │
│   }                                                                          │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│ STEP 6: NSE EXTRANET API (External)                                          │
│                                                                              │
│   URL: https://www.connect2nse.com/extranet-api/common/content/2.0           │
│   Params: segment=CM&folderPath=                                             │
│   Headers: Authorization: Bearer <token>                                     │
│                                                                              │
│   Response:                                                                  │
│   {                                                                          │
│     "data": [                                                                │
│       {"name": "file1.csv", "type": "File", "size": 1024, ...},              │
│       {"name": "Reports", "type": "Folder", ...}                             │
│     ]                                                                        │
│   }                                                                          │
└─────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│ STEP 7: CLIENT RESPONSE                                                      │
│                                                                              │
│   HTTP 200 OK                                                                │
│   {                                                                          │
│     "status": "success",                                                     │
│     "message": "Files fetched successfully",                                 │
│     "data": [                                                                │
│       {"name": "file1.csv", "is_folder": false, "size": 1024},               │
│       {"name": "Reports", "is_folder": true}                                 │
│     ],                                                                       │
│     "meta": {"total_files": 2, "outer": "common", "segment": "CM"}           │
│   }                                                                          │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 5. Core Components Deep Dive

### 5.1 Configuration System (`internal/config/config.go`)

```go
// Config structure loaded from YAML
type Config struct {
    Server   ServerConfig   // HTTP server settings
    Database DatabaseConfig // SQL Server connection
    Redis    RedisConfig    // Redis cache settings
    Extranet ExtranetConfig // NSE API credentials
    SFTP     SFTPConfig     // BSE SFTP settings
    Auth     AuthConfig     // Authentication settings
    Logger   LoggerConfig   // Logging configuration
}

// Loading flow:
// 1. Read configs/config.yaml
// 2. Apply environment variable overrides
// 3. Apply defaults for missing values
// 4. Unmarshal into Config struct
```

### 5.2 HTTP Client with Retry Logic (`internal/repository/extranet.go`)

```
┌─────────────────────────────────────────────────────────────────┐
│                    HTTP CLIENT CONFIGURATION                     │
├─────────────────────────────────────────────────────────────────┤
│  Transport Settings:                                             │
│  • MaxIdleConns: 100         (connection pooling)                │
│  • MaxIdleConnsPerHost: 10   (per-host pool)                     │
│  • TLSHandshakeTimeout: 10s  (TLS negotiation)                   │
│  • ResponseHeaderTimeout: 120s (wait for headers)                │
│  • IdleConnTimeout: 90s      (keep-alive duration)               │
├─────────────────────────────────────────────────────────────────┤
│  Retry Strategy:                                                 │
│  • Max Retries: 3                                                │
│  • Retry Delay: 5s, 10s, 20s (exponential backoff)               │
│  • Retry On: Network errors, 5xx errors                          │
│  • No Retry On: 404 (not found)                                  │
│  • Token Refresh On: 401, 403, 803                               │
└─────────────────────────────────────────────────────────────────┘
```

### 5.3 SFTP Connection Pool (`internal/repository/sftp.go`)

```
┌─────────────────────────────────────────────────────────────────┐
│                     SFTP CONNECTION POOL                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐     │
│  │  Client  │   │  Client  │   │  Client  │   │   ...    │     │
│  │    #1    │   │    #2    │   │    #3    │   │ (max 10) │     │
│  └──────────┘   └──────────┘   └──────────┘   └──────────┘     │
│       ↑              ↑              ↑              ↑            │
│       └──────────────┴──────────────┴──────────────┘            │
│                          │                                       │
│                    ┌─────┴─────┐                                 │
│                    │   Pool    │                                 │
│                    │  Manager  │                                 │
│                    └───────────┘                                 │
│                          │                                       │
│         ┌────────────────┴────────────────┐                     │
│         │                                 │                      │
│    getClient()                      putClient()                  │
│    • Reuse existing                 • Return to pool             │
│    • Create new if needed           • Close if pool full         │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### 5.4 Token Management Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                    TOKEN CACHING HIERARCHY                       │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  Request comes in                                                │
│         │                                                        │
│         ▼                                                        │
│  ┌─────────────────┐                                             │
│  │  1. Check Redis │ ─── Token found? ──→ Use cached token       │
│  │  (Fastest)      │         │                                   │
│  └─────────────────┘         │ No                                │
│                              ▼                                   │
│  ┌─────────────────┐                                             │
│  │ 2. Check SQL DB │ ─── Token found? ──→ Cache in Redis         │
│  │  (for today)    │         │               & use it            │
│  └─────────────────┘         │                                   │
│                              │ No                                │
│                              ▼                                   │
│  ┌─────────────────┐                                             │
│  │3. Login to NSE  │ ─── Get new token ──→ Store in DB           │
│  │   API           │                        Cache in Redis       │
│  └─────────────────┘                        Return token         │
│                                                                  │
│  Token Expiry: 10 hours (refreshed daily)                        │
│  Redis Key: "extranet:token"                                     │
│  DB Table: tbl_zInfo_Credential_extranet_token                   │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 6. External Integrations

### 6.1 NSE Extranet API

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/login/2.0` | POST | Get authentication token |
| `/{outer}/content/2.0` | GET | List files in directory |
| `/{outer}/file/download/2.0` | GET | Download file |

**Outer Types:**
- `common` - Publicly available files
- `member` - Member-specific files

**Segments:**
- `CM` - Cash Market
- `FO` - Futures & Options
- `CD` - Currency Derivatives
- `COM` - Commodities

### 6.2 BSE SFTP Server

```
Host: 43.228.178.14
Port: 3313
Protocol: SSH/SFTP
Authentication: Username/Password
```

### 6.3 SQL Server Database

**Key Tables:**
| Table | Purpose |
|-------|---------|
| `tbl_zInfo_Credential_extranet_token` | NSE API token storage |
| `tbl_BhavCopy_*` | BhavCopy market data |

### 6.4 Redis Cache

**Keys Used:**
| Key | TTL | Purpose |
|-----|-----|---------|
| `extranet:token` | 10h | Cached NSE API token |

---

## 7. Authentication Flow

### Two Authentication Methods

```
┌──────────────────────────────────────────────────────────────────┐
│                    AUTHENTICATION METHODS                        │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│  METHOD 1: Bearer Token (For Users)                              │
│  ─────────────────────────────────                               │
│  Header: Authorization: Bearer <jwt_token>                       │
│                                                                  │
│  Flow:                                                           │
│  1. Extract token from header                                    │
│  2. Call ERP system to verify: POST /v1/user/verify-user         │
│  3. ERP returns user_id if valid                                 │
│  4. Set user_id in request context                               │
│                                                                  │
│  METHOD 2: API Type (For Automated Systems)                      │
│  ──────────────────────────────────────────                      │
│  Query Param: ?api_type=scheduler OR ?api_type=erp               │
│                                                                  │
│  Flow:                                                           │
│  1. Check query parameter api_type                               │
│  2. If "scheduler" or "erp", grant access                        │
│  3. Set user_id = api_type value                                 │
│                                                                  │
│  WHICH ROUTES NEED AUTH?                                         │
│  ─────────────────────────                                       │
│  • /api/v1/extranet/* - NO AUTH (public)                         │
│  • /api/v1/sftp/*     - REQUIRES AUTH                            │
│  • /api/v1/bhavcopy/* - REQUIRES AUTH                            │
│  • /api/v1/health     - NO AUTH                                  │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 8. API Reference

### Extranet APIs (No Auth Required)

#### POST /api/v1/extranet/files
List files from NSE Extranet.

**Request:**
```json
{
    "outer": "common",      // "common" or "member"
    "segment": "CM",        // "CM", "FO", "CD", "COM"
    "path": "",             // Folder path (empty for root)
    "page": 1,              // Optional: pagination
    "per_page": 50          // Optional: items per page
}
```

**Response:**
```json
{
    "status": "success",
    "message": "Files fetched successfully",
    "data": [
        {
            "name": "report.csv",
            "lastUpdated": "2025-11-29T10:00:00Z",
            "size": 1024,
            "is_folder": false,
            "is_download": false
        }
    ],
    "meta": {
        "total_files": 100,
        "outer": "common",
        "segment": "CM"
    }
}
```

#### GET /api/v1/extranet/download
Download file from NSE Extranet.

**Query Params:**
- `path`: Folder path
- `file_name`: File name

**Alternative URL:**
- `GET /api/v1/extranet/download/{path}/{file_name}`

---

### SFTP APIs (Auth Required)

#### POST /api/v1/sftp/browse
Browse SFTP directory.

**Headers:**
```
Authorization: Bearer <token>
```

**Request:**
```json
{
    "path": "/reports"  // Empty string for root
}
```

#### GET /api/v1/sftp/download
Download file from SFTP.

**Query Params:**
- `path`: Directory path
- `file_name`: File name

---

### BhavCopy APIs (Auth Required)

#### GET /api/v1/bhavcopy/process
Process and store BhavCopy data.

**Query Params:**
- `flag`: Processing flag

#### GET /api/v1/bhavcopy/fetch
Fetch stored BhavCopy data.

**Query Params:**
- `flag`: Data flag

---

### Health Check

#### GET /api/v1/health
Detailed health status with dependency checks.

**Response:**
```json
{
    "healthy": true,
    "version": "1.0.0",
    "dependencies": {
        "database": {"status": "healthy"},
        "redis": {"status": "healthy"}
    }
}
```

---

## 9. Configuration Guide

### Main Configuration File: `backend/configs/config.yaml`

```yaml
# ═══════════════════════════════════════════════════════════════
# SERVER CONFIGURATION
# ═══════════════════════════════════════════════════════════════
server:
  host: "192.168.119.188"    # Bind address (0.0.0.0 for all interfaces)
  port: 8085                  # HTTP port
  environment: "development"  # "development" or "production"
  read_timeout: "300s"        # Max time to read request
  write_timeout: "600s"       # Max time to write response (IMPORTANT!)
  idle_timeout: "300s"        # Keep-alive timeout

# ═══════════════════════════════════════════════════════════════
# DATABASE (SQL Server)
# ═══════════════════════════════════════════════════════════════
database:
  host: "192.168.102.125"
  port: 1433
  database: "RTRMS"           # Main database
  database_rms: "RMS"         # Secondary database
  username: "sa"
  password: "963852"
  max_open_conns: 25          # Connection pool max size
  max_idle_conns: 5           # Idle connections to keep

# ═══════════════════════════════════════════════════════════════
# REDIS CACHE
# ═══════════════════════════════════════════════════════════════
redis:
  host: "192.168.119.197"
  port: 6379
  password: "anv@123"
  db: 0
  pool_size: 10

# ═══════════════════════════════════════════════════════════════
# NSE EXTRANET API
# ═══════════════════════════════════════════════════════════════
extranet:
  base_url: "https://www.connect2nse.com/extranet-api"
  member_code: "14275"        # Your NSE member code
  login_id: "CTCL"            # Login username
  password: "oIy1DsaeiWwwh1HInkEjTw=="  # Encrypted password
  timeout: "180s"             # API call timeout
  max_retries: 3              # Retry attempts
  retry_delay: "5s"           # Base delay between retries
  token_expiry: "10h"         # Token cache duration

# ═══════════════════════════════════════════════════════════════
# BSE SFTP SERVER
# ═══════════════════════════════════════════════════════════════
sftp:
  host: "43.228.178.14"
  port: 3313
  username: "aspl6405"
  password: "Arham@#2025"
  max_conns: 10               # Connection pool size
  timeout: "30s"              # Connection timeout

# ═══════════════════════════════════════════════════════════════
# AUTHENTICATION
# ═══════════════════════════════════════════════════════════════
auth:
  jwt_secret: "your-secret-key"
  token_expiry: "24h"
  erp_verify_url: "http://192.168.102.167:3008/v1/user/verify-user"
  allowed_roles: ["user", "admin", "scheduler", "erp"]
```

---

## 10. Running the Project

### Quick Start

```powershell
# 1. Start Backend (from extranet_go directory)
cd backend
go run .\cmd\server\main.go

# Expected output:
# [GIN-debug] POST   /api/v1/extranet/files
# [GIN-debug] GET    /api/v1/extranet/download
# ...
# Starting HTTP server on 192.168.119.188:8085

# 2. Start Frontend (new terminal)
cd frontend
go run .\server.go

# Expected output:
# 🌐 Frontend server starting on 192.168.119.188:3000
```

### Access Points

| Service | URL |
|---------|-----|
| Backend API | http://192.168.119.188:8085/api/v1/ |
| Swagger Docs | http://192.168.119.188:8085/swagger/index.html |
| Health Check | http://192.168.119.188:8085/health |
| Frontend UI | http://192.168.119.188:3000 |

### Build for Production

```powershell
cd backend
go build -o bin/extranet-server.exe cmd/server/main.go
.\bin\extranet-server.exe
```

---

## 11. Common Issues & Solutions

### Issue 1: "context canceled" Error

**Symptom:**
```
Failed to read response body: context canceled
```

**Cause:** The HTTP context is cancelled before the response body is fully read.

**Solution:** Don't call `cancel()` until after `io.ReadAll(resp.Body)` completes.

```go
// ❌ WRONG
resp, err := client.Do(req)
cancel()  // Cancels context immediately!
body, err := io.ReadAll(resp.Body)  // FAILS!

// ✅ CORRECT
resp, err := client.Do(req)
body, err := io.ReadAll(resp.Body)
cancel()  // Only after body is read
```

---

### Issue 2: Redis "invalid password" Error

**Symptom:**
```
Redis error: ERR invalid password
```

**Cause:** Wrong Redis password in config.

**Solution:** Update `redis.password` in `configs/config.yaml`.

---

### Issue 3: NSE API Timeout

**Symptom:**
```
timeout awaiting response headers
```

**Cause:** NSE Extranet API has variable response times (200ms to 2+ minutes).

**Solution:** Increase timeouts:
```yaml
extranet:
  timeout: "180s"  # Increase from default

server:
  write_timeout: "600s"  # Must be larger than extranet.timeout
```

---

### Issue 4: Token Refresh Loop

**Symptom:** Endless retry loop with 401/403/803 errors.

**Cause:** Token refresh is failing silently.

**Solution:** Check:
1. NSE credentials in config
2. Network connectivity to connect2nse.com
3. Database write permissions for token storage

---

## 12. Development Guide

### Adding a New API Endpoint

**Step 1: Define Route** (`internal/api/v1/routes.go`)
```go
router.GET("/new-endpoint", h.NewHandler)
```

**Step 2: Add Handler** (`internal/api/v1/handlers/handlers.go`)
```go
// @Summary My new endpoint
// @Description Does something useful
// @Tags mygroup
// @Accept json
// @Produce json
// @Success 200 {object} SuccessResponse
// @Router /new-endpoint [get]
func (h *Handlers) NewHandler(c *gin.Context) {
    result, err := h.services.MyService.DoSomething(c.Request.Context())
    if err != nil {
        RespondWithError(c, errors.InternalError("Failed", err))
        return
    }
    c.JSON(200, SuccessResponse{Status: "success", Data: result})
}
```

**Step 3: Add Service Method** (`internal/service/services.go`)
```go
func (s *MyService) DoSomething(ctx context.Context) (interface{}, error) {
    return s.repos.MyRepo.GetData(ctx)
}
```

**Step 4: Regenerate Swagger**
```bash
cd backend
swag init -g cmd/server/main.go -o docs
```

---

### Error Handling Pattern

```go
// Use structured errors from internal/pkg/errors
import "extranet-go/internal/pkg/errors"

// Validation error (400)
errors.ValidationError("Invalid input", err)

// Not found (404)
errors.NotFound("Resource not found", err)

// External API error (502)
errors.ExternalAPIError("NSE API failed", err)

// Database error (500)
errors.DatabaseError("Query failed", err)
```

---

### Logging Best Practices

```go
// Use structured logging
h.logger.Infow("Operation started",
    "user_id", userID,
    "operation", "download",
    "file", filename)

h.logger.Errorw("Operation failed",
    "error", err,
    "attempt", attempt,
    "timeout", timeout)
```

---

## Summary

This project is a **Go-based financial data integration system** that:

1. **Connects to NSE Extranet** to browse/download regulatory files
2. **Connects to BSE SFTP** for exchange data
3. **Processes BhavCopy** market data
4. **Uses 3-layer architecture** (API → Service → Repository)
5. **Implements robust error handling** with retries and token refresh
6. **Caches tokens** in Redis and SQL Server
7. **Provides Swagger documentation** for API testing

**Key files to understand:**
- `cmd/server/main.go` - Entry point
- `internal/api/v1/routes.go` - All routes
- `internal/repository/extranet.go` - NSE API integration
- `configs/config.yaml` - All configuration

---

*Last Updated: November 29, 2025*
