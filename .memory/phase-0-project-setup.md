# Phase 0: Project Setup & Foundation

**Duration**: Week 1-2 (2 weeks)  
**Goal**: Setup development environment, project structure, dan basic infrastructure

## Objectives
- ✅ Initialize project repositories
- ✅ Setup development environment
- ✅ Configure CI/CD pipeline
- ✅ Setup basic infrastructure (local dev)
- ✅ Create project documentation structure

## Tasks Breakdown

### 1. Project Initialization

#### Frontend Setup
```bash
# Initialize Next.js 15 project
npx create-next-app@latest frontend --typescript --tailwind --app --no-src-dir
cd frontend

# Install core dependencies
npm install zustand @tanstack/react-query
npm install lucide-react
npm install zod react-hook-form @hookform/resolvers
npm install class-variance-authority clsx tailwind-merge
npm install @radix-ui/react-* (primitives)
```

#### Backend Setup (Go - Recommended)
```bash
# Initialize Go module
mkdir backend
cd backend
go mod init github.com/gethuksec/platform

# Install core dependencies
go get github.com/gofiber/fiber/v3
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get github.com/golang-jwt/jwt/v5
go get github.com/go-playground/validator/v10
go get github.com/rs/zerolog
go get github.com/spf13/viper
```

#### Database Setup
```bash
# PostgreSQL setup (Docker)
docker run --name gethuksec-postgres \
  -e POSTGRES_PASSWORD=dev_password \
  -e POSTGRES_DB=gethuksec \
  -p 5432:5432 \
  -d postgres:16

# Redis setup (Docker)
docker run --name gethuksec-redis \
  -p 6379:6379 \
  -d redis:7-alpine
```

### 2. Project Structure

```
gethuksec-TrainingPlatform/
├── frontend/
│   ├── app/              # Next.js App Router
│   ├── components/       # React components
│   ├── lib/              # Utilities, configs
│   ├── hooks/            # Custom hooks
│   ├── stores/           # Zustand stores
│   └── types/            # TypeScript types
├── backend/
│   ├── cmd/              # Application entry points
│   ├── internal/
│   │   ├── handlers/     # HTTP handlers
│   │   ├── models/       # Database models
│   │   ├── services/     # Business logic
│   │   ├── middleware/   # HTTP middleware
│   │   └── config/       # Configuration
│   └── pkg/              # Shared packages
├── infrastructure/
│   ├── docker/           # Dockerfiles
│   ├── k8s/              # Kubernetes manifests
│   └── terraform/        # Infrastructure as code (optional)
├── database/
│   ├── migrations/       # SQL migrations
│   └── seeds/            # Seed data
└── docs/                 # Documentation
```

### 3. Development Environment

#### Environment Variables
```bash
# .env.local (frontend)
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_APP_URL=http://localhost:3000

# .env (backend)
DATABASE_URL=postgres://user:pass@localhost:5432/gethuksec
REDIS_URL=redis://localhost:6379
JWT_SECRET=your-secret-key
PORT=8080
ENV=development
```

#### Docker Setup (CRITICAL: Docker-based dari awal)

**Dockerfiles untuk semua services:**

```dockerfile
# frontend/Dockerfile
FROM node:20-alpine AS base

# Install dependencies only when needed
FROM base AS deps
RUN apk add --no-cache libc6-compat
WORKDIR /app
COPY package.json package-lock.json* ./
RUN npm ci

# Rebuild the source code only when needed
FROM base AS builder
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
RUN npm run build

# Production image, copy all the files and run next
FROM base AS runner
WORKDIR /app

ENV NODE_ENV production

RUN addgroup --system --gid 1001 nodejs
RUN adduser --system --uid 1001 nextjs

COPY --from=builder /app/public ./public
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static

USER nextjs

EXPOSE 3000

ENV PORT 3000
ENV HOSTNAME "0.0.0.0"

CMD ["node", "server.js"]
```

```dockerfile
# backend/Dockerfile
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/main .

# Non-root user
RUN adduser -D -u 1000 appuser
USER appuser

EXPOSE 8080

CMD ["./main"]
```

#### Docker Compose (Local Dev - Full Stack)
```yaml
# docker-compose.yml
version: '3.8'

services:
  # PostgreSQL Database
  postgres:
    image: postgres:16-alpine
    container_name: gethuksec-postgres
    environment:
      POSTGRES_DB: gethuksec
      POSTGRES_USER: gethuksec
      POSTGRES_PASSWORD: dev_password
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./database/migrations:/docker-entrypoint-initdb.d
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U gethuksec"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks:
      - gethuksec-network

  # Redis Cache
  redis:
    image: redis:7-alpine
    container_name: gethuksec-redis
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    command: redis-server --appendonly yes
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 5
    networks:
      - gethuksec-network

  # Backend API
  backend:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: gethuksec-backend
    environment:
      DATABASE_URL: postgres://gethuksec:dev_password@postgres:5432/gethuksec?sslmode=disable
      REDIS_URL: redis://redis:6379
      JWT_SECRET: dev_jwt_secret_change_in_production
      PORT: 8080
      ENV: development
    ports:
      - "8080:8080"
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    volumes:
      - ./backend:/app
      - /app/node_modules
    networks:
      - gethuksec-network
    restart: unless-stopped

  # Frontend
  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
      target: builder
    container_name: gethuksec-frontend
    environment:
      NEXT_PUBLIC_API_URL: http://localhost:8080
      NEXT_PUBLIC_APP_URL: http://localhost:3000
    ports:
      - "3000:3000"
    depends_on:
      - backend
    volumes:
      - ./frontend:/app
      - /app/node_modules
      - /app/.next
    networks:
      - gethuksec-network
    restart: unless-stopped
    command: npm run dev

volumes:
  postgres_data:
  redis_data:

networks:
  gethuksec-network:
    driver: bridge
```

#### Docker Compose (Production)
```yaml
# docker-compose.prod.yml
version: '3.8'

services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: ${POSTGRES_DB}
      POSTGRES_USER: ${POSTGRES_USER}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    networks:
      - gethuksec-network
    restart: always
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${POSTGRES_USER}"]
      interval: 10s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data
    command: redis-server --appendonly yes --requirepass ${REDIS_PASSWORD}
    networks:
      - gethuksec-network
    restart: always

  backend:
    build:
      context: ./backend
      dockerfile: Dockerfile
    image: gethuksec/backend:latest
    environment:
      DATABASE_URL: postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@postgres:5432/${POSTGRES_DB}?sslmode=disable
      REDIS_URL: redis://:${REDIS_PASSWORD}@redis:6379
      JWT_SECRET: ${JWT_SECRET}
      PORT: 8080
      ENV: production
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    networks:
      - gethuksec-network
    restart: always
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3

  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
    image: gethuksec/frontend:latest
    environment:
      NEXT_PUBLIC_API_URL: ${NEXT_PUBLIC_API_URL}
      NEXT_PUBLIC_APP_URL: ${NEXT_PUBLIC_APP_URL}
    depends_on:
      - backend
    networks:
      - gethuksec-network
    restart: always

  # Nginx Reverse Proxy (Optional)
  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./infrastructure/nginx/nginx.conf:/etc/nginx/nginx.conf
      - ./infrastructure/nginx/ssl:/etc/nginx/ssl
    depends_on:
      - frontend
      - backend
    networks:
      - gethuksec-network
    restart: always

volumes:
  postgres_data:
  redis_data:

networks:
  gethuksec-network:
    driver: bridge
```

### 4. CI/CD Pipeline (Docker-based)

#### GitHub Actions Workflow
```yaml
# .github/workflows/ci.yml
name: CI/CD

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main, develop]

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository }}

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      # Test Frontend
      - name: Test Frontend
        run: |
          cd frontend
          npm ci
          npm run lint
          npm run type-check
          npm run test
      
      # Test Backend
      - name: Test Backend
        run: |
          cd backend
          go test ./...
          go vet ./...

  build:
    needs: test
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write
    steps:
      - uses: actions/checkout@v4
      
      - name: Set up Docker Buildx
        uses: docker/setup-buildx-action@v3
      
      - name: Log in to Container Registry
        uses: docker/login-action@v3
        with:
          registry: ${{ env.REGISTRY }}
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      
      # Build Backend
      - name: Build Backend Image
        uses: docker/build-push-action@v5
        with:
          context: ./backend
          push: ${{ github.event_name != 'pull_request' }}
          tags: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}-backend:${{ github.sha }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
      
      # Build Frontend
      - name: Build Frontend Image
        uses: docker/build-push-action@v5
        with:
          context: ./frontend
          push: ${{ github.event_name != 'pull_request' }}
          tags: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}-frontend:${{ github.sha }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
      
      # Security Scan
      - name: Run Trivy vulnerability scanner
        uses: aquasecurity/trivy-action@master
        with:
          image-ref: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}-backend:${{ github.sha }}
          format: 'sarif'
          output: 'trivy-results.sarif'
      
      - name: Upload Trivy results
        uses: github/codeql-action/upload-sarif@v2
        with:
          sarif_file: 'trivy-results.sarif'

  deploy:
    needs: build
    if: github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Deploy to Production
        run: |
          # Deploy using docker-compose or Kubernetes
          # Example: docker-compose -f docker-compose.prod.yml up -d
```

### 5. Code Quality Tools

#### Frontend
- ESLint + TypeScript ESLint
- Prettier
- Husky (pre-commit hooks)

#### Backend
- golangci-lint
- gofmt
- go vet

### 6. Documentation Setup

- README.md (project overview)
- CONTRIBUTING.md (development guidelines)
- API.md (API documentation structure)
- ARCHITECTURE.md (system architecture)

## Deliverables
- [ ] Project repositories initialized
- [ ] **Dockerfiles untuk frontend & backend**
- [ ] **Docker Compose untuk development (full stack)**
- [ ] **Docker Compose untuk production**
- [ ] Development environment working (Docker-based)
- [ ] CI/CD pipeline configured (Docker build & push)
- [ ] Basic project structure
- [ ] Code quality tools configured
- [ ] Initial documentation
- [ ] **Quick start script untuk Docker**

## Quick Start Commands

```bash
# Development
docker-compose up -d

# Production
docker-compose -f docker-compose.prod.yml up -d

# Rebuild after changes
docker-compose build --no-cache
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all
docker-compose down
```

## Next Phase
→ **Phase 1: Core Infrastructure & Authentication**

