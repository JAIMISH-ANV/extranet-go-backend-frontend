# Extranet Go Backend - Node.js Implementation

## Quick Start Guide

### 1. Prerequisites
- Node.js 18+ installed
- SQL Server accessible
- Redis accessible (optional)

### 2. Setup

```bash
# Install dependencies
npm install

# Copy and configure
cp config/config.example.yaml config/config.yaml
# Edit config/config.yaml with your credentials

# Or use environment variables
cp .env.example .env
# Edit .env with your settings
```

### 3. Run

```bash
# Development (auto-reload)
npm run dev

# Production
npm start

# Or use the start script
# Windows:
start.bat

# Linux/Mac:
chmod +x start.sh
./start.sh
```

### 4. Test

Server should start on http://localhost:8085

```bash
# Health check
curl http://localhost:8085/api/v1/health

# List files (NSE Extranet)
curl -X POST http://localhost:8085/api/v1/extranet/files \
  -H "Content-Type: application/json" \
  -d '{"outer":"CM","segment":"Daily Reports","path":""}'
```

## Architecture Overview

```
┌─────────────────┐
│   HTTP Client   │
└────────┬────────┘
         │
    ┌────▼────────────────────────┐
    │  Express.js Server          │
    │  - Middleware (Auth, CORS)  │
    │  - Routes                   │
    └────┬────────────────────────┘
         │
    ┌────▼────────────┐
    │  Controllers    │ ◄── Request Handlers
    └────┬────────────┘
         │
    ┌────▼────────────┐
    │   Services      │ ◄── Business Logic
    └────┬────────────┘
         │
    ┌────▼────────────┐
    │  Repositories   │ ◄── Data Access
    └────┬────────────┘
         │
    ┌────▼─────────────────────────┐
    │  External Systems            │
    │  - NSE Extranet API          │
    │  - BSE SFTP                  │
    │  - SQL Server                │
    │  - Redis                     │
    │  - ERP System                │
    └──────────────────────────────┘
```

## API Endpoints

All endpoints are prefixed with `/api/v1`

### Public Endpoints

- `GET /health` - Health check
- `POST /extranet/files` - List NSE files
- `GET /extranet/download` - Download NSE file

### Protected Endpoints (require auth)

- `POST /sftp/browse` - Browse SFTP directory
- `GET /sftp/download` - Download SFTP file
- `GET /bhavcopy/process` - Process BhavCopy
- `GET /bhavcopy/fetch` - Fetch BhavCopy data

## Configuration

Edit `config/config.yaml`:

```yaml
server:
  port: 8085
  environment: "development"

database:
  host: "your-sql-server"
  port: 1433
  database: "RTRMS"
  username: "sa"
  password: "your-password"

redis:
  host: "your-redis-host"
  port: 6379
  password: "your-redis-password"

extranet:
  base_url: "https://www.connect2nse.com/extranet-api"
  member_code: "your-member-code"
  login_id: "your-login-id"
  password: "your-password"

sftp:
  host: "your-sftp-host"
  port: 3313
  username: "your-username"
  password: "your-password"
```

## Project Structure

```
backend_nodejs/
├── src/
│   ├── server.js                 # Entry point
│   ├── config/                   # Configuration
│   ├── database/                 # DB connections
│   ├── repositories/             # Data access
│   ├── services/                 # Business logic
│   ├── controllers/              # HTTP handlers
│   ├── routes/                   # API routes
│   ├── middleware/               # Auth, logging
│   └── utils/                    # Helpers
├── config/
│   └── config.example.yaml       # Config template
├── package.json
├── start.bat                     # Windows start script
├── start.sh                      # Linux/Mac start script
└── README.md
```

## Key Features

✅ **NSE Extranet Integration** - Browse and download files from NSE API
✅ **BSE SFTP Integration** - Browse and download files via SFTP
✅ **Token Management** - Automatic token refresh and caching
✅ **Authentication** - Bearer token + api_type parameter support
✅ **Health Checks** - Monitor database and Redis connectivity
✅ **Error Handling** - Structured error responses
✅ **Logging** - Request logging with Winston
✅ **Graceful Shutdown** - Clean connection cleanup

## Troubleshooting

### Server won't start

1. Check Node.js version: `node --version` (should be 18+)
2. Verify `config/config.yaml` exists and is valid
3. Check database connectivity
4. Review logs for specific errors

### Database connection errors

- Ensure SQL Server is running and accessible
- Verify credentials in config
- Check firewall rules
- Install ODBC Driver 17 for SQL Server

### SFTP connection errors

- Test SFTP credentials manually
- Check network connectivity
- Verify SFTP host and port

### NSE API timeouts

- NSE API can be slow (2+ minutes for some requests)
- Increase `extranet.timeout` in config
- Check `extranet.max_retries` setting

## Development

```bash
# Install dependencies
npm install

# Run in dev mode (auto-reload)
npm run dev

# Run tests (when implemented)
npm test
```

## Production Deployment

1. Set `NODE_ENV=production`
2. Use PM2 or similar process manager
3. Configure reverse proxy (nginx)
4. Set up SSL/TLS certificates
5. Configure log rotation
6. Set proper file permissions

## Support

For issues or questions, contact the development team.
