# GethukSec Training Platform

Platform training cybersecurity online dengan model gamifikasi, fokus pada OWASP security frameworks.

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Git

### Development Setup

```bash
# Clone repository
git clone <repository-url>
cd gethuksec-TrainingPlatform

# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all services
docker-compose down
```

### Access Services
- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **PostgreSQL**: localhost:5432
- **Redis**: localhost:6379

## 📁 Project Structure

```
gethuksec-TrainingPlatform/
├── frontend/          # Next.js 15 frontend
├── backend/           # Go backend API
├── infrastructure/    # Docker, K8s configs
├── database/          # Migrations & seeds
└── docs/              # Documentation
```

## 🛠️ Tech Stack

- **Frontend**: Next.js 15, TypeScript, Tailwind CSS
- **Backend**: Go (Fiber), PostgreSQL, Redis
- **Infrastructure**: Docker, Docker Compose
- **Design**: Blue theme (gethuksec.id style)

## 📚 Documentation

Lihat folder `.memory/` untuk dokumentasi lengkap:
- Phase-by-phase development guide
- Design system
- Docker deployment strategy

## 🔧 Development

```bash
# Rebuild after changes
docker-compose build --no-cache
docker-compose up -d

# Run migrations
docker-compose exec backend migrate up

# Access database
docker-compose exec postgres psql -U gethuksec gethuksec
```

## 📝 License

Copyright © 2025 Gethuk Security

