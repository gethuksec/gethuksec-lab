# Docker-Based Deployment Strategy

## Overview

Seluruh aplikasi GethukSec menggunakan Docker untuk deployment yang cepat dan konsisten. Semua services (frontend, backend, database, cache) di-containerize.

## Architecture

```
┌─────────────────────────────────────────┐
│         Nginx (Reverse Proxy)           │
│         Port 80/443                     │
└──────────────┬──────────────────────────┘
               │
    ┌──────────┴──────────┐
    │                     │
┌───▼────┐         ┌──────▼───┐
│Frontend│         │ Backend  │
│ :3000  │         │  :8080   │
└────────┘         └────┬─────┘
                        │
        ┌───────────────┼───────────────┐
        │               │               │
    ┌───▼───┐      ┌────▼────┐    ┌────▼────┐
    │Postgres│      │  Redis  │    │  Docker │
    │ :5432  │      │  :6379  │    │  Engine │
    └────────┘      └─────────┘    │ (Labs)  │
                                   └─────────┘
```

## Docker Compose Files

### Development (`docker-compose.yml`)
- Hot reload untuk frontend & backend
- Volume mounting untuk live code changes
- Development environment variables
- Exposed ports untuk debugging

### Production (`docker-compose.prod.yml`)
- Optimized builds
- Health checks
- Restart policies
- Nginx reverse proxy
- SSL/TLS support
- Resource limits

## Deployment Workflow

### 1. Local Development
```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Rebuild after dependency changes
docker-compose build --no-cache
docker-compose up -d
```

### 2. CI/CD Pipeline
```yaml
1. Code pushed to repository
2. GitHub Actions triggered
3. Run tests (unit, integration)
4. Build Docker images
5. Security scan (Trivy)
6. Push to container registry
7. Deploy to production (if main branch)
```

### 3. Production Deployment

#### Option A: Docker Compose (Simple)
```bash
# On production server
git pull origin main
docker-compose -f docker-compose.prod.yml pull
docker-compose -f docker-compose.prod.yml up -d
docker-compose -f docker-compose.prod.yml exec backend migrate up
```

#### Option B: Kubernetes (Scalable)
```bash
# Apply Kubernetes manifests
kubectl apply -f infrastructure/k8s/

# Rolling update
kubectl set image deployment/backend backend=gethuksec/backend:latest
kubectl rollout status deployment/backend
```

## Environment Variables

### Development (.env)
```bash
# Database
POSTGRES_DB=gethuksec
POSTGRES_USER=gethuksec
POSTGRES_PASSWORD=dev_password

# Redis
REDIS_PASSWORD=

# Backend
JWT_SECRET=dev_secret
ENV=development

# Frontend
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_APP_URL=http://localhost:3000
```

### Production (.env.prod)
```bash
# Database
POSTGRES_DB=gethuksec_prod
POSTGRES_USER=gethuksec_prod
POSTGRES_PASSWORD=${SECURE_PASSWORD}

# Redis
REDIS_PASSWORD=${SECURE_PASSWORD}

# Backend
JWT_SECRET=${SECURE_JWT_SECRET}
ENV=production

# Frontend
NEXT_PUBLIC_API_URL=https://api.gethuksec.id
NEXT_PUBLIC_APP_URL=https://gethuksec.id
```

## Health Checks

### Backend Health Endpoint
```go
// backend/internal/handlers/health.go
func HealthCheck(c *fiber.Ctx) error {
    checks := map[string]interface{}{
        "status": "healthy",
        "database": checkDatabase(),
        "redis": checkRedis(),
        "docker": checkDocker(),
    }
    
    status := 200
    for _, check := range checks {
        if check != "ok" {
            status = 503
        }
    }
    
    return c.Status(status).JSON(checks)
}
```

### Docker Compose Health Checks
```yaml
healthcheck:
  test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8080/health"]
  interval: 30s
  timeout: 10s
  retries: 3
  start_period: 40s
```

## Resource Limits

### Development
```yaml
# No limits for development
```

### Production
```yaml
deploy:
  resources:
    limits:
      cpus: '2'
      memory: 2G
    reservations:
      cpus: '1'
      memory: 1G
```

## Backup Strategy

### Database Backup
```bash
# Automated daily backup
docker-compose exec postgres pg_dump -U gethuksec gethuksec > backup_$(date +%Y%m%d).sql

# Restore
docker-compose exec -T postgres psql -U gethuksec gethuksec < backup_20250101.sql
```

### Volume Backup
```bash
# Backup volumes
docker run --rm -v gethuksec_postgres_data:/data -v $(pwd):/backup alpine tar czf /backup/postgres_backup.tar.gz /data
```

## Monitoring

### Container Logs
```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f backend

# Last 100 lines
docker-compose logs --tail=100 backend
```

### Resource Usage
```bash
# Container stats
docker stats

# Specific container
docker stats gethuksec-backend
```

## Troubleshooting

### Container won't start
```bash
# Check logs
docker-compose logs service-name

# Check container status
docker-compose ps

# Restart service
docker-compose restart service-name
```

### Database connection issues
```bash
# Check if postgres is healthy
docker-compose exec postgres pg_isready -U gethuksec

# Test connection from backend
docker-compose exec backend ping postgres
```

### Port conflicts
```bash
# Check what's using the port
lsof -i :8080

# Change port in docker-compose.yml
ports:
  - "8081:8080"  # Host:Container
```

## Security Best Practices

1. **Non-root users** dalam containers
2. **Read-only filesystems** untuk stateless services
3. **Secrets management** menggunakan Docker secrets atau env files
4. **Network isolation** dengan Docker networks
5. **Image scanning** dengan Trivy sebelum deployment
6. **Minimal base images** (alpine-based)
7. **No secrets in Dockerfiles** - use build args or secrets

## Scaling

### Horizontal Scaling (Docker Compose)
```yaml
# Scale backend instances
docker-compose up -d --scale backend=3

# Load balancer required (nginx/traefik)
```

### Kubernetes Scaling
```bash
# Auto-scaling
kubectl autoscale deployment backend --min=2 --max=10 --cpu-percent=80

# Manual scaling
kubectl scale deployment backend --replicas=5
```

## Quick Deployment Script

```bash
#!/bin/bash
# deploy.sh

set -e

echo "🚀 Deploying GethukSec..."

# Pull latest images
docker-compose -f docker-compose.prod.yml pull

# Run migrations
docker-compose -f docker-compose.prod.yml exec -T backend migrate up

# Restart services
docker-compose -f docker-compose.prod.yml up -d

# Health check
sleep 10
curl -f http://localhost/health || exit 1

echo "✅ Deployment successful!"
```

## Benefits of Docker-Based Deployment

1. **Consistency**: Same environment dev/staging/prod
2. **Speed**: Quick deployment dengan `docker-compose up`
3. **Isolation**: Services tidak saling interfere
4. **Scalability**: Easy horizontal scaling
5. **Rollback**: Quick rollback dengan image tags
6. **Portability**: Run anywhere Docker is installed
7. **Version Control**: Image tags untuk versioning

