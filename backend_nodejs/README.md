# Extranet Go Backend (Node.js)

Node.js backend for NSE Extranet file management and BSE SFTP integration. Provides REST APIs for browsing/downloading files from NSE Extranet API and BSE SFTP server, with BhavCopy data processing.

## Architecture (3-Layer)

```
src/
├── server.js              → Entry point, HTTP server setup
├── config/               → Configuration management
├── database/             → Database connections (SQL Server, Redis)
├── repositories/         → Data access layer (NSE API, SFTP, DB)
├── services/             → Business logic layer
├── controllers/          → HTTP request handlers
├── routes/               → API route definitions
├── middleware/           → Authentication, logging, error handling
└── utils/                → Logger, error types, helpers
```

**Data Flow**: Route → Middleware → Controller → Service → Repository → External System

## Prerequisites

- **Node.js** 18+ (with ES modules support)
- **SQL Server** (for token storage, BhavCopy data)
- **Redis** (optional, for caching)
- **ODBC Driver 17 for SQL Server** (for mssql package)

## Quick Start

### 1. Install Dependencies

```bash
cd backend_nodejs
npm install
```

### 2. Configure

Copy the example config and update with your credentials:

```bash
cp config/config.example.yaml config/config.yaml
```

Edit `config/config.yaml` with your database, Redis, NSE, and SFTP credentials.

Alternatively, use environment variables (see `.env.example`):

```bash
cp .env.example .env
# Edit .env with your settings
```

### 3. Run the Server

**Development mode** (with auto-reload):
```bash
npm run dev
```

**Production mode**:
```bash
npm start
```

Server will start on port `8085` (configurable in `config.yaml`).

## API Endpoints

Base URL: `http://localhost:8085/api/v1`

### Extranet Routes (NSE)

#### List Files
```bash
POST /api/v1/extranet/files
Content-Type: application/json

{
  "outer": "CM",
  "segment": "Daily Reports",
  "path": "",
  "page": 1,
  "per_page": 50
}
```

#### Download File
```bash
# Query param style
GET /api/v1/extranet/download?path=/CM/Daily%20Reports&file_name=report.csv

# Wildcard path style
GET /api/v1/extranet/download/CM/Daily%20Reports/report.csv
```

### SFTP Routes (BSE) - Requires Authentication

#### Browse Directory
```bash
POST /api/v1/sftp/browse
Authorization: Bearer <token>
Content-Type: application/json

{
  "path": "/path/to/directory"
}
```

#### Download File
```bash
GET /api/v1/sftp/download?path=/directory&file_name=file.csv
Authorization: Bearer <token>
```

### BhavCopy Routes - Requires Authentication

#### Process BhavCopy
```bash
GET /api/v1/bhavcopy/process?flag=CM
Authorization: Bearer <token>
```

#### Fetch BhavCopy
```bash
GET /api/v1/bhavcopy/fetch?flag=CM
Authorization: Bearer <token>
```

### Health Check

```bash
GET /api/v1/health
```

Response:
```json
{
  "healthy": true,
  "version": "1.0.0",
  "dependencies": {
    "database": {
      "status": "healthy"
    },
    "redis": {
      "status": "healthy"
    }
  }
}
```

## Authentication

Routes marked "Requires Authentication" support two methods:

### 1. Bearer Token
```bash
Authorization: Bearer <token>
```

Token is verified against the ERP system at `auth.erp_verify_url`.

### 2. API Type Query Parameter
```bash
?api_type=scheduler
# or
?api_type=erp
```

## Configuration

Configuration is loaded from `config/config.yaml` with environment variable overrides.

### Key Settings

| Config Path | Environment Variable | Description |
|------------|---------------------|-------------|
| `server.port` | `PORT` | HTTP server port (default: 8085) |
| `database.host` | `DATABASE_HOST` | SQL Server host |
| `database.password` | `DATABASE_PASSWORD` | SQL Server password |
| `redis.host` | `REDIS_HOST` | Redis host |
| `extranet.base_url` | `NSE_EXTRANET_BASE_URL` | NSE API URL |
| `sftp.host` | `SFTP_HOST` | BSE SFTP host |
| `auth.erp_verify_url` | `AUTH_ERP_VERIFY_URL` | ERP token verification URL |

## Project Structure

```
backend_nodejs/
├── config/
│   └── config.example.yaml       # Configuration template
├── src/
│   ├── config/
│   │   └── config.js             # Config loader
│   ├── database/
│   │   ├── db.js                 # SQL Server connection
│   │   └── redis.js              # Redis connection
│   ├── repositories/
│   │   ├── extranet.repository.js    # NSE API integration
│   │   ├── sftp.repository.js        # SFTP integration
│   │   ├── auth.repository.js        # Authentication
│   │   └── health.repository.js      # Health checks
│   ├── services/
│   │   ├── extranet.service.js       # Extranet business logic
│   │   ├── sftp.service.js           # SFTP business logic
│   │   ├── auth.service.js           # Auth business logic
│   │   ├── health.service.js         # Health check logic
│   │   └── bhavcopy.service.js       # BhavCopy processing
│   ├── controllers/
│   │   ├── extranet.controller.js    # Extranet handlers
│   │   ├── sftp.controller.js        # SFTP handlers
│   │   ├── bhavcopy.controller.js    # BhavCopy handlers
│   │   └── health.controller.js      # Health check handler
│   ├── routes/
│   │   └── index.js                  # Route definitions
│   ├── middleware/
│   │   └── index.js                  # Auth, logging, CORS
│   ├── utils/
│   │   ├── logger.js                 # Winston logger
│   │   └── errors.js                 # Custom error types
│   └── server.js                     # Main entry point
├── package.json
├── .env.example
└── README.md
```

## Error Handling

The API uses structured error responses:

```json
{
  "status": "error",
  "message": "Human-readable error message",
  "error_code": "ERROR_TYPE",
  "request_id": "uuid",
  "stack": "..." // Only in development mode
}
```

### Error Types

- `VALIDATION_ERROR` (400) - Invalid request parameters
- `AUTHENTICATION_ERROR` (401) - Authentication failed
- `NOT_FOUND` (404) - Resource not found
- `DATABASE_ERROR` (500) - Database operation failed
- `EXTERNAL_API_ERROR` (502) - External API call failed
- `INTERNAL_ERROR` (500) - Generic server error

## Logging

Logs are written to console in JSON format (configurable in `config.yaml`).

Each request is logged with:
- Request ID (UUID)
- Method and path
- Response status and duration
- User ID (if authenticated)

## Common Issues & Solutions

### "Connection refused" to SQL Server

Ensure SQL Server is running and accessible. Check:
- `database.host` and `database.port` in config
- SQL Server allows remote connections
- Windows Firewall rules

### "ODBC Driver not found"

Install **ODBC Driver 17 for SQL Server**:
- Windows: https://docs.microsoft.com/en-us/sql/connect/odbc/download-odbc-driver-for-sql-server
- Linux: Follow Microsoft's installation guide

### "ECONNREFUSED" to Redis

Redis is optional for caching. The server will start without Redis, but token caching will be disabled.

### NSE API timeout errors

NSE Extranet has variable response times. Adjust `extranet.timeout` in config:

```yaml
extranet:
  timeout: "180s"  # Increase for slow responses
  max_retries: 3
  retry_delay: "5s"
```

### SFTP connection failures

Verify SFTP credentials and network access:
```bash
# Test SFTP connection
sftp -P 3313 username@host
```

## Development

### Running with nodemon

```bash
npm run dev
```

nodemon will automatically restart the server when you make changes.

### Environment Variables

Create `.env` file for local development:

```bash
NODE_ENV=development
PORT=8085
DATABASE_PASSWORD=your_password
REDIS_PASSWORD=your_redis_password
```

### Debug Mode

Enable debug output:

```bash
DEBUG_SFTP_ERRORS=1 npm start
```

## Production Deployment

1. **Set environment to production**:
   ```bash
   NODE_ENV=production
   ```

2. **Use a process manager** (PM2 recommended):
   ```bash
   npm install -g pm2
   pm2 start src/server.js --name extranet-backend
   pm2 save
   pm2 startup
   ```

3. **Configure reverse proxy** (nginx/Apache) for SSL termination

4. **Set proper file permissions** on config files containing credentials

## Differences from Go Backend

This Node.js backend is functionally equivalent to the Go backend with:

- **Same API endpoints** and request/response formats
- **Same 3-layer architecture** (Repository → Service → Controller)
- **Same authentication** methods (Bearer token + api_type param)
- **Same external integrations** (NSE API, BSE SFTP, SQL Server, Redis, ERP)

Key differences:
- Uses Express.js instead of Gin
- Uses Winston for logging instead of Zap
- ES modules (`import`/`export`) instead of CommonJS
- Promise-based async/await instead of goroutines
- npm/Node.js ecosystem instead of Go modules

## License

Proprietary - Internal use only

## Support

For issues or questions, contact the development team.
