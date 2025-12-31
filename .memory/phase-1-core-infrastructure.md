# Phase 1: Core Infrastructure & Authentication

**Duration**: Week 3-6 (4 weeks)  
**Goal**: Setup database, authentication system, basic UI components, dan user management

## Objectives
- ✅ Database schema implementation
- ✅ Authentication system (JWT, password hashing)
- ✅ Basic UI components & design system
- ✅ User management (CRUD)
- ✅ Session management
- ✅ Email verification (basic)
- ✅ **Docker-based development workflow**
- ✅ **Health checks & monitoring**

## Tasks Breakdown

### 1. Database Schema Implementation

#### Migration Files
```sql
-- database/migrations/001_initial_schema.sql
-- Users table
CREATE TABLE users (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  email VARCHAR(255) UNIQUE NOT NULL,
  username VARCHAR(50) UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  role VARCHAR(20) DEFAULT 'user',
  tier VARCHAR(20) DEFAULT 'free',
  points INTEGER DEFAULT 0,
  rank INTEGER DEFAULT 0,
  streak_count INTEGER DEFAULT 0,
  last_activity_at TIMESTAMPTZ,
  email_verified BOOLEAN DEFAULT FALSE,
  avatar_url TEXT,
  bio TEXT,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW(),
  deleted_at TIMESTAMPTZ
);

-- Sessions table
CREATE TABLE sessions (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token VARCHAR(255) UNIQUE NOT NULL,
  ip_address INET,
  user_agent TEXT,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  last_activity_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_users_email ON users(email) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_username ON users(username) WHERE deleted_at IS NULL;
CREATE INDEX idx_sessions_token ON sessions(token);
CREATE INDEX idx_sessions_user ON sessions(user_id);
```

#### Go Models (GORM)
```go
// backend/internal/models/user.go
package models

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type User struct {
    ID            uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
    Email         string    `gorm:"uniqueIndex;not null"`
    Username      string    `gorm:"uniqueIndex;not null"`
    PasswordHash  string    `gorm:"not null"`
    Role          string    `gorm:"default:user"`
    Tier          string    `gorm:"default:free"`
    Points        int       `gorm:"default:0"`
    Rank          int       `gorm:"default:0"`
    StreakCount   int       `gorm:"default:0"`
    LastActivityAt *time.Time
    EmailVerified bool
    AvatarURL     *string
    Bio           *string
    CreatedAt     time.Time
    UpdatedAt     time.Time
    DeletedAt     gorm.DeletedAt `gorm:"index"`
}
```

### 2. Authentication System

#### Password Hashing (Argon2id)
```go
// backend/internal/auth/password.go
package auth

import (
    "golang.org/x/crypto/argon2"
    "crypto/rand"
    "encoding/base64"
    "errors"
)

func HashPassword(password string) (string, error) {
    salt := make([]byte, 16)
    if _, err := rand.Read(salt); err != nil {
        return "", err
    }
    
    hash := argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
    
    return base64.RawStdEncoding.EncodeToString(append(salt, hash...)), nil
}

func VerifyPassword(password, hashedPassword string) (bool, error) {
    // Implementation
}
```

#### JWT Token Management
```go
// backend/internal/auth/jwt.go
package auth

import (
    "github.com/golang-jwt/jwt/v5"
    "time"
)

type Claims struct {
    UserID string `json:"user_id"`
    Role   string `json:"role"`
    Tier   string `json:"tier"`
    jwt.RegisteredClaims
}

func GenerateToken(userID, role, tier string) (string, error) {
    claims := Claims{
        UserID: userID,
        Role:   role,
        Tier:   tier,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * 24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(jwtSecret))
}
```

#### Auth Handlers
```go
// backend/internal/handlers/auth.go
package handlers

func Register(c *fiber.Ctx) error {
    // 1. Validate input
    // 2. Check if user exists
    // 3. Hash password
    // 4. Create user
    // 5. Generate token
    // 6. Return response
}

func Login(c *fiber.Ctx) error {
    // 1. Validate input
    // 2. Find user
    // 3. Verify password
    // 4. Generate token
    // 5. Create session
    // 6. Return response
}

func Logout(c *fiber.Ctx) error {
    // 1. Get token from request
    // 2. Invalidate session
    // 3. Return response
}

func GetMe(c *fiber.Ctx) error {
    // 1. Get user from context (middleware)
    // 2. Return user data
}
```

### 3. Frontend Authentication

#### Auth Store (Zustand)
```typescript
// frontend/stores/auth.ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface User {
  id: string;
  email: string;
  username: string;
  role: string;
  tier: string;
  points: number;
}

interface AuthState {
  user: User | null;
  token: string | null;
  login: (user: User, token: string) => void;
  logout: () => void;
  isAuthenticated: () => boolean;
}

export const useAuth = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      token: null,
      login: (user, token) => set({ user, token }),
      logout: () => set({ user: null, token: null }),
      isAuthenticated: () => get().token !== null,
    }),
    { name: 'auth-storage' }
  )
);
```

#### Auth API Client
```typescript
// frontend/lib/api/auth.ts
import { useAuth } from '@/stores/auth';

export async function register(data: RegisterData) {
  const response = await fetch('/api/auth/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  return response.json();
}

export async function login(email: string, password: string) {
  const response = await fetch('/api/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password }),
  });
  return response.json();
}
```

### 4. Design System Implementation

#### Tailwind Config (GethukSec Blue Theme)
```typescript
// frontend/tailwind.config.ts
export default {
  theme: {
    extend: {
      colors: {
        // Blue Theme (from gethuksec.id)
        primary: {
          blue: '#0066FF',
          'blue-dark': '#0052CC',
          'blue-light': '#3385FF',
        },
        accent: {
          cyan: '#00D4FF',
          purple: '#6B5FFF',
        },
        bg: {
          primary: '#0A0E1A',
          secondary: '#111827',
          tertiary: '#1F2937',
        },
        surface: {
          DEFAULT: 'rgba(17, 24, 39, 0.8)',
          glass: 'rgba(17, 24, 39, 0.6)',
        },
        text: {
          primary: '#F9FAFB',
          secondary: '#D1D5DB',
          muted: '#9CA3AF',
        },
      },
      fontFamily: {
        heading: ['Space Grotesk', 'Inter', 'system-ui', 'sans-serif'],
        body: ['Inter', 'system-ui', 'sans-serif'],
        mono: ['JetBrains Mono', 'Fira Code', 'monospace'],
      },
      backgroundImage: {
        'gradient-primary': 'linear-gradient(135deg, #0066FF, #00D4FF)',
        'gradient-secondary': 'linear-gradient(135deg, #6B5FFF, #0066FF)',
        'gradient-mesh': `
          radial-gradient(circle at 20% 50%, rgba(0, 102, 255, 0.15) 0%, transparent 50%),
          radial-gradient(circle at 80% 80%, rgba(0, 212, 255, 0.1) 0%, transparent 50%),
          radial-gradient(circle at 40% 20%, rgba(107, 95, 255, 0.1) 0%, transparent 50%)
        `,
      },
      boxShadow: {
        'glow': '0 0 30px rgba(0, 102, 255, 0.3)',
        'blue-sm': '0 2px 8px rgba(0, 102, 255, 0.1)',
        'blue-md': '0 4px 16px rgba(0, 102, 255, 0.15)',
        'blue-lg': '0 8px 32px rgba(0, 102, 255, 0.2)',
      },
    },
  },
};
```

#### Base Components
```typescript
// frontend/components/ui/button.tsx
import { cva, type VariantProps } from 'class-variance-authority';
import { cn } from '@/lib/utils';

const buttonVariants = cva(
  'inline-flex items-center justify-center rounded-md font-medium transition-colors',
  {
    variants: {
      variant: {
        primary: 'bg-accent-primary text-bg-primary hover:shadow-lg',
        ghost: 'bg-transparent border border-border-default',
        danger: 'bg-accent-danger text-white',
      },
      size: {
        sm: 'px-3 py-1.5 text-sm',
        md: 'px-4 py-2 text-base',
        lg: 'px-6 py-3 text-lg',
      },
    },
  }
);

export function Button({ variant, size, className, ...props }) {
  return (
    <button
      className={cn(buttonVariants({ variant, size }), className)}
      {...props}
    />
  );
}
```

### 5. UI Pages

#### Login Page
```typescript
// frontend/app/login/page.tsx
'use client';

import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { login } from '@/lib/api/auth';
import { useAuth } from '@/stores/auth';

const loginSchema = z.object({
  email: z.string().email(),
  password: z.string().min(8),
});

export default function LoginPage() {
  const { login: setAuth } = useAuth();
  const form = useForm({
    resolver: zodResolver(loginSchema),
  });

  const onSubmit = async (data) => {
    const result = await login(data.email, data.password);
    if (result.success) {
      setAuth(result.user, result.token);
      router.push('/dashboard');
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-bg-primary">
      <form onSubmit={form.handleSubmit(onSubmit)}>
        {/* Form fields */}
      </form>
    </div>
  );
}
```

### 6. Middleware & Security

#### Auth Middleware (Backend)
```go
// backend/internal/middleware/auth.go
func RequireAuth(c *fiber.Ctx) error {
    token := c.Get("Authorization")
    if token == "" {
        return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
    }
    
    // Verify JWT
    claims, err := verifyToken(token)
    if err != nil {
        return c.Status(401).JSON(fiber.Map{"error": "Invalid token"})
    }
    
    // Set user in context
    c.Locals("userID", claims.UserID)
    c.Locals("role", claims.Role)
    
    return c.Next()
}
```

#### Rate Limiting
```go
// backend/internal/middleware/ratelimit.go
func RateLimit(maxRequests int, window time.Duration) fiber.Handler {
    // Redis-based rate limiting
}
```

## Deliverables
- [ ] Database schema implemented & migrated
- [ ] Authentication system (register, login, logout)
- [ ] JWT token management
- [ ] Password hashing (Argon2id)
- [ ] Basic UI components (Button, Input, Card)
- [ ] Design system (colors, typography, spacing)
- [ ] Login/Register pages
- [ ] User profile page (basic)
- [ ] Auth middleware
- [ ] Rate limiting
- [ ] Session management
- [ ] **Docker containers running (frontend, backend, postgres, redis)**
- [ ] **Health check endpoints**
- [ ] **Docker Compose working for development**

## Testing Checklist
- [ ] User registration flow
- [ ] User login flow
- [ ] JWT token validation
- [ ] Password hashing verification
- [ ] Protected routes
- [ ] Session expiration
- [ ] Rate limiting on auth endpoints
- [ ] **Docker containers start successfully**
- [ ] **Health checks working**
- [ ] **Services communicate via Docker network**

## Development Workflow (Docker-based)

```bash
# Start all services
docker-compose up -d

# Run database migrations
docker-compose exec backend migrate up

# View logs
docker-compose logs -f backend
docker-compose logs -f frontend

# Access services
# Frontend: http://localhost:3000
# Backend API: http://localhost:8080
# PostgreSQL: localhost:5432
# Redis: localhost:6379

# Stop all
docker-compose down
```

## Next Phase
→ **Phase 2: Learning System Foundation**

