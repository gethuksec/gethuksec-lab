# Phase 7: Advanced Features & Scaling

**Duration**: Week 35-40 (6 weeks)  
**Goal**: Implement certification system, advanced analytics, enterprise features, performance optimization, dan scaling

## Objectives
- ✅ Certification system
- ✅ Advanced analytics & reporting
- ✅ Enterprise features (teams, SSO)
- ✅ Performance optimization
- ✅ Caching strategy
- ✅ Monitoring & observability
- ✅ API documentation
- ✅ Internationalization (i18n)

## Tasks Breakdown

### 1. Certification System

#### Certificates Table
```sql
-- database/migrations/007_certificates.sql
CREATE TABLE certificates (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  category_id UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
  verification_code VARCHAR(32) UNIQUE NOT NULL DEFAULT gen_random_uuid()::text,
  certificate_url TEXT,
  issued_at TIMESTAMPTZ DEFAULT NOW(),
  UNIQUE(user_id, category_id)
);

CREATE INDEX idx_certificates_user ON certificates(user_id);
CREATE INDEX idx_certificates_verification ON certificates(verification_code);
```

#### Certificate Service
```go
// backend/internal/services/certificate.go
func (s *CertificateService) IssueCertificate(userID, categoryID string) (*Certificate, error) {
    // Check if user completed category
    completed, err := s.isCategoryCompleted(userID, categoryID)
    if !completed {
        return nil, errors.New("category not completed")
    }
    
    // Check if certificate already issued
    existing, err := s.certificateRepo.GetByUserAndCategory(userID, categoryID)
    if err == nil && existing != nil {
        return existing, nil
    }
    
    // Generate certificate PDF
    pdfURL, err := s.generateCertificatePDF(userID, categoryID)
    if err != nil {
        return nil, err
    }
    
    // Create certificate record
    certificate := &Certificate{
        UserID:          userID,
        CategoryID:      categoryID,
        VerificationCode: generateVerificationCode(),
        CertificateURL:  pdfURL,
        IssuedAt:        time.Now(),
    }
    
    return s.certificateRepo.Create(certificate)
}

func (s *CertificateService) generateCertificatePDF(userID, categoryID string) (string, error) {
    user, _ := s.userRepo.GetByID(userID)
    category, _ := s.categoryRepo.GetByID(categoryID)
    
    // Use PDF generation library (e.g., gofpdf, wkhtmltopdf)
    pdf := s.pdfGenerator.New()
    pdf.AddPage()
    pdf.SetFont("Arial", "B", 16)
    pdf.Cell(40, 10, "Certificate of Completion")
    pdf.Ln(20)
    pdf.SetFont("Arial", "", 12)
    pdf.Cell(40, 10, fmt.Sprintf("This certifies that %s", user.Username))
    pdf.Ln(10)
    pdf.Cell(40, 10, fmt.Sprintf("has completed %s", category.Title))
    
    // Save to storage (S3, local filesystem)
    filename := fmt.Sprintf("cert-%s-%s.pdf", userID, categoryID)
    url, err := s.storage.UploadPDF(pdf, filename)
    
    return url, err
}
```

#### Certificate Verification
```go
// backend/internal/handlers/certificates.go
func VerifyCertificate(c *fiber.Ctx) error {
    code := c.Query("code")
    
    certificate, err := certificateService.GetByVerificationCode(code)
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "Certificate not found"})
    }
    
    user, _ := userService.GetByID(certificate.UserID)
    category, _ := categoryService.GetByID(certificate.CategoryID)
    
    return c.JSON(fiber.Map{
        "valid": true,
        "user": fiber.Map{
            "username": user.Username,
        },
        "category": fiber.Map{
            "title": category.Title,
        },
        "issued_at": certificate.IssuedAt,
    })
}
```

### 2. Advanced Analytics

#### Analytics Service
```go
// backend/internal/services/analytics.go
func (s *AnalyticsService) GetUserEngagement(userID string, period string) (*EngagementStats, error) {
    startDate, endDate := s.getPeriodDates(period)
    
    stats := &EngagementStats{
        ChallengesSolved:    s.attemptRepo.CountSolved(userID, startDate, endDate),
        ModulesCompleted:     s.progressRepo.CountCompleted(userID, startDate, endDate),
        LabTimeSpent:        s.instanceRepo.GetTotalLabTime(userID, startDate, endDate),
        WriteupsPublished:   s.postRepo.CountWriteups(userID, startDate, endDate),
        ForumPosts:          s.postRepo.CountPosts(userID, startDate, endDate),
        AverageSolveTime:    s.attemptRepo.GetAvgSolveTime(userID, startDate, endDate),
    }
    
    return stats, nil
}

func (s *AnalyticsService) GetPlatformMetrics(period string) (*PlatformMetrics, error) {
    startDate, endDate := s.getPeriodDates(period)
    
    metrics := &PlatformMetrics{
        TotalUsers:           s.userRepo.Count(startDate, endDate),
        ActiveUsers:          s.userRepo.CountActive(startDate, endDate),
        ChallengesSolved:     s.attemptRepo.CountAllSolved(startDate, endDate),
        LabInstancesSpawned:   s.instanceRepo.CountAll(startDate, endDate),
        Revenue:              s.subscriptionRepo.GetRevenue(startDate, endDate),
        ConversionRate:       s.calculateConversionRate(startDate, endDate),
    }
    
    return metrics, nil
}
```

#### Analytics Dashboard
```typescript
// frontend/app/admin/analytics/page.tsx
export default function AnalyticsPage() {
  const [period, setPeriod] = useState<'7d' | '30d' | '90d' | 'all'>('30d');
  
  const { data: metrics } = useQuery({
    queryKey: ['analytics', period],
    queryFn: () => api.get(`/api/admin/analytics?period=${period}`),
  });
  
  return (
    <div className="container mx-auto py-8">
      <div className="flex items-center justify-between mb-8">
        <h1 className="text-3xl font-bold">Analytics</h1>
        <Select value={period} onValueChange={setPeriod}>
          <option value="7d">Last 7 days</option>
          <option value="30d">Last 30 days</option>
          <option value="90d">Last 90 days</option>
          <option value="all">All time</option>
        </Select>
      </div>
      
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <MetricCard
          title="Total Users"
          value={metrics?.total_users}
          change={metrics?.users_change}
        />
        <MetricCard
          title="Active Users"
          value={metrics?.active_users}
          change={metrics?.active_change}
        />
        <MetricCard
          title="Challenges Solved"
          value={metrics?.challenges_solved}
          change={metrics?.solves_change}
        />
        <MetricCard
          title="Revenue"
          value={`$${metrics?.revenue}`}
          change={metrics?.revenue_change}
        />
      </div>
      
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <EngagementChart data={metrics?.engagement_data} />
        <ConversionFunnel data={metrics?.funnel_data} />
      </div>
    </div>
  );
}
```

### 3. Enterprise Features

#### Teams System
```sql
CREATE TABLE teams (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  name VARCHAR(100) NOT NULL,
  slug VARCHAR(100) UNIQUE NOT NULL,
  owner_id UUID NOT NULL REFERENCES users(id),
  plan VARCHAR(20) DEFAULT 'enterprise',
  max_members INTEGER DEFAULT 50,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE team_members (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  team_id UUID NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role VARCHAR(20) DEFAULT 'member' CHECK (role IN ('owner', 'admin', 'member')),
  joined_at TIMESTAMPTZ DEFAULT NOW(),
  UNIQUE(team_id, user_id)
);
```

#### SSO Integration (SAML/OAuth)
```go
// backend/internal/auth/sso.go
func (s *SSOService) HandleSAMLRequest(c *fiber.Ctx) error {
    // SAML authentication flow
    // 1. Receive SAML request
    // 2. Validate signature
    // 3. Extract user attributes
    // 4. Create or update user
    // 5. Generate session token
    // 6. Redirect to dashboard
}
```

### 4. Performance Optimization

#### Caching Strategy
```go
// backend/internal/cache/redis.go
func (c *Cache) GetOrSet(key string, ttl time.Duration, fn func() (interface{}, error)) (interface{}, error) {
    // Try to get from cache
    val, err := c.redis.Get(c.ctx, key).Result()
    if err == nil {
        return val, nil
    }
    
    // Cache miss, execute function
    result, err := fn()
    if err != nil {
        return nil, err
    }
    
    // Set in cache
    c.redis.Set(c.ctx, key, result, ttl)
    
    return result, nil
}

// Usage
func GetModule(slug string) (*Module, error) {
    return cache.GetOrSet(
        fmt.Sprintf("module:%s", slug),
        5*time.Minute,
        func() (interface{}, error) {
            return moduleRepo.GetBySlug(slug)
        },
    ).(*Module), nil
}
```

#### Database Query Optimization
```go
// Use eager loading to prevent N+1 queries
func (r *ModuleRepository) GetWithChallenges(slug string) (*Module, error) {
    var module Module
    err := r.db.
        Preload("Challenges", "is_active = ?", true).
        Preload("Category").
        Where("slug = ?", slug).
        First(&module).Error
    
    return &module, err
}
```

#### CDN & Static Assets
```typescript
// next.config.js
module.exports = {
  images: {
    domains: ['cdn.gethuksec.id'],
  },
  assetPrefix: process.env.CDN_URL,
};
```

### 5. Monitoring & Observability

#### OpenTelemetry Setup
```go
// backend/internal/observability/tracing.go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/trace"
)

func (h *Handler) SubmitFlag(c *fiber.Ctx) error {
    ctx, span := otel.Tracer("gethuksec-api").Start(c.Context(), "submit-flag")
    defer span.End()
    
    span.SetAttributes(
        attribute.String("user.id", userID),
        attribute.String("challenge.id", challengeID),
    )
    
    // Business logic
    
    span.SetStatus(codes.Ok, "Flag submitted successfully")
    return c.JSON(result)
}
```

#### Health Checks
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

### 6. API Documentation

#### OpenAPI/Swagger
```go
// backend/docs/swagger.go
//go:generate swag init

// @Summary Submit flag
// @Description Submit a flag for a challenge
// @Tags challenges
// @Accept json
// @Produce json
// @Param id path string true "Challenge ID"
// @Param body body SubmitFlagRequest true "Flag submission"
// @Success 200 {object} SubmitFlagResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/challenges/{id}/submit [post]
func SubmitFlag(c *fiber.Ctx) error {
    // Implementation
}
```

### 7. Internationalization

#### i18n Setup
```typescript
// frontend/lib/i18n.ts
import { createI18n } from 'next-intl';

export const i18n = createI18n({
  locales: ['en', 'id'],
  defaultLocale: 'id',
  messages: {
    en: {
      common: {
        welcome: 'Welcome',
        login: 'Login',
      },
    },
    id: {
      common: {
        welcome: 'Selamat Datang',
        login: 'Masuk',
      },
    },
  },
});
```

## Deliverables
- [ ] Certification system
- [ ] Certificate PDF generation
- [ ] Certificate verification
- [ ] Advanced analytics
- [ ] Analytics dashboard
- [ ] Enterprise features (teams)
- [ ] SSO integration
- [ ] Performance optimization
- [ ] Caching implementation
- [ ] Monitoring & observability
- [ ] API documentation
- [ ] Internationalization

## Testing Checklist
- [ ] Issue certificate
- [ ] Verify certificate
- [ ] Analytics data accurate
- [ ] Caching works correctly
- [ ] Performance improvements measurable
- [ ] Monitoring alerts work
- [ ] SSO authentication
- [ ] Team management

## Post-Launch Considerations
- [ ] Load testing
- [ ] Security audit
- [ ] Performance tuning
- [ ] Scalability planning
- [ ] Disaster recovery
- [ ] Backup strategy

## Next Steps
→ **Production Deployment & Launch**

