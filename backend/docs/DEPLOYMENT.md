# Deployment Guide

## Prerequisites

### System Requirements
- **OS**: Linux/Windows/macOS
- **Memory**: Minimum 512MB RAM, Recommended 2GB
- **CPU**: 2+ cores recommended
- **Storage**: 1GB available space

### Dependencies
- Go 1.21+ (for building from source)
- SQL Server 2019+ or compatible
- Redis 6.0+
- Docker (for containerized deployment)

## Configuration

1. **Copy Configuration File**
   ```bash
   cp configs/config.example.yaml configs/config.yaml
   ```

2. **Update Configuration**
   Edit `configs/config.yaml` with your environment settings:
   - Database connection details
   - Redis connection details
   - NSE Extranet credentials
   - SFTP server details
   - JWT secrets

## Deployment Options

### Option 1: Binary Deployment

1. **Build the Application**
   ```bash
   # Linux/macOS
   ./scripts/build.sh
   
   # Windows
   ./scripts/build.bat
   ```

2. **Run Database Migrations**
   ```bash
   ./bin/extranet-server-linux-amd64 migration up
   ```

3. **Start the Server**
   ```bash
   ./bin/extranet-server-linux-amd64
   ```

### Option 2: Docker Deployment

1. **Build Docker Image**
   ```bash
   docker build -t extranet-go:latest .
   ```

2. **Run with Docker Compose**
   ```bash
   docker-compose up -d
   ```

### Option 3: Kubernetes Deployment

1. **Apply Kubernetes Manifests**
   ```bash
   kubectl apply -f deployments/k8s/
   ```

## Environment Variables

Override configuration with environment variables:

```bash
export DATABASE_HOST=your-db-host
export DATABASE_PASSWORD=your-db-password
export REDIS_HOST=your-redis-host
export EXTRANET_PASSWORD=your-extranet-password
export JWT_SECRET=your-jwt-secret
```

## Health Checks

The application provides health check endpoints:

- **Basic Health**: `GET /health`
- **Detailed Health**: `GET /api/v1/health`

## Monitoring

### Metrics
Prometheus metrics are available at `/metrics`:
- HTTP request metrics
- Database connection pool metrics
- Redis connection metrics
- Custom business metrics

### Logging
Logs are written to:
- Console (development)
- File (production): `logs/app.log`
- Structured JSON format

### Tracing
Distributed tracing support via OpenTelemetry.

## Security Considerations

1. **JWT Secrets**: Use strong, randomly generated secrets
2. **Database Passwords**: Use strong passwords and rotate regularly
3. **Network Security**: Use TLS/SSL for all external connections
4. **File Permissions**: Ensure config files have restricted permissions
5. **Container Security**: Use non-root user in containers

## Performance Tuning

### Database
- Adjust connection pool sizes based on load
- Monitor query performance
- Use read replicas for read-heavy workloads

### Redis
- Configure appropriate memory policies
- Monitor memory usage
- Use clustering for high availability

### Application
- Tune worker pool sizes
- Monitor memory and CPU usage
- Use connection pooling for external services

## Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Check connection string format
   - Verify network connectivity
   - Check firewall rules

2. **Redis Connection Failed**
   - Verify Redis is running
   - Check Redis configuration
   - Verify network connectivity

3. **High Memory Usage**
   - Check for memory leaks
   - Monitor goroutine count
   - Review file handling logic

### Debug Mode
Enable debug logging:
```yaml
logger:
  level: "debug"
```

### Profiling
Access profiling endpoints:
- `/debug/pprof/`
- `/debug/pprof/heap`
- `/debug/pprof/goroutine`

## Backup and Recovery

### Database Backup
Regular backups of SQL Server database:
```bash
# Example backup script
sqlcmd -S server -d database -Q "BACKUP DATABASE..."
```

### Configuration Backup
Backup configuration files and certificates.

## Scaling

### Horizontal Scaling
- Deploy multiple instances behind a load balancer
- Use shared Redis for session storage
- Ensure database can handle increased connections

### Vertical Scaling
- Increase memory and CPU as needed
- Monitor resource usage patterns
- Optimize connection pool sizes

## Migration from Python Version

1. **Data Migration**: Existing database schemas are compatible
2. **API Compatibility**: APIs maintain backward compatibility
3. **Configuration**: Update configuration format from INI to YAML
4. **Authentication**: Same authentication mechanism
5. **Gradual Rollout**: Run both versions in parallel during migration
