# Extranet Go - Modern Implementation

A high-performance Go implementation of the NSE Extranet and SFTP utilities with modern architecture patterns.

## Features

- **High Performance**: Connection pooling, streaming, and efficient resource management
- **Reliability**: Circuit breakers, retry mechanisms, and comprehensive error handling
- **Scalability**: Horizontal scaling support with stateless design
- **Security**: JWT authentication, input validation, and audit logging
- **Observability**: Comprehensive monitoring, logging, and tracing

## Architecture

```
cmd/
├── server/          # HTTP server entrypoint
└── migration/       # Database migration tool

internal/
├── api/            # HTTP handlers and routing
├── service/        # Business logic layer
├── repository/     # Data access layer
├── client/         # External service clients
├── middleware/     # HTTP middleware
├── config/         # Configuration management
└── pkg/            # Internal utilities

pkg/
├── auth/           # Authentication utilities
├── cache/          # Caching layer
├── circuit/        # Circuit breaker
├── logger/         # Logging utilities
└── validator/      # Input validation

configs/            # Configuration files
docs/              # API documentation
scripts/           # Build and deployment scripts
```

## Quick Start

1. **Setup Environment**
   ```bash
   cp configs/config.example.yaml configs/config.yaml
   # Edit config.yaml with your settings
   ```

2. **Install Dependencies**
   ```bash
   go mod tidy
   ```

3. **Run Database Migrations**
   ```bash
   go run cmd/migration/main.go up
   ```

4. **Start Server**
   ```bash
   go run cmd/server/main.go
   ```

## API Endpoints

### Extranet APIs
- `POST /api/v1/extranet/files` - List NSE extranet files
- `GET /api/v1/extranet/download/{fileId}` - Download file (streaming)

### SFTP APIs  
- `POST /api/v1/sftp/browse` - Browse SFTP directories
- `GET /api/v1/sftp/download` - Download SFTP file (streaming)

### BhavCopy APIs
- `GET /api/v1/bhavcopy/process` - Process BhavCopy data
- `GET /api/v1/bhavcopy/fetch` - Retrieve processed data

### System APIs
- `GET /api/v1/health` - Health check with dependency status

## Configuration

See `configs/config.example.yaml` for all available configuration options.

## Development

### Prerequisites
- Go 1.21+
- SQL Server 2019+
- Redis 6.0+

### Running Tests
```bash
go test ./...
```

### Building
```bash
go build -o bin/extranet-server cmd/server/main.go
```

## Deployment

Docker images and Kubernetes manifests are available in the `deployments/` directory.

## Monitoring

- Prometheus metrics available at `/metrics`
- Health checks at `/health`
- pprof profiling at `/debug/pprof/`

## License

Internal use only.
