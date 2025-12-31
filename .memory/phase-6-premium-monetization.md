# Phase 6: Premium Features & Monetization

**Duration**: Week 29-34 (6 weeks)  
**Goal**: Implement payment integration, premium tier features, subscription management, dan feature gating

## Objectives
- ✅ Payment integration (Stripe/Midtrans)
- ✅ Subscription management
- ✅ Premium tier features
- ✅ Feature gating
- ✅ Usage limits (free tier)
- ✅ Subscription webhooks
- ✅ Billing dashboard

## Tasks Breakdown

### 1. Subscription System

#### Subscriptions Table
```sql
-- database/migrations/006_subscriptions.sql
CREATE TABLE subscriptions (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  tier VARCHAR(20) NOT NULL CHECK (tier IN ('free', 'premium', 'enterprise')),
  status VARCHAR(20) NOT NULL CHECK (status IN ('active', 'canceled', 'expired', 'past_due')),
  
  -- Payment provider info
  provider VARCHAR(20) CHECK (provider IN ('stripe', 'midtrans')),
  provider_subscription_id VARCHAR(255),
  provider_customer_id VARCHAR(255),
  
  -- Billing
  current_period_start TIMESTAMPTZ,
  current_period_end TIMESTAMPTZ,
  cancel_at_period_end BOOLEAN DEFAULT FALSE,
  canceled_at TIMESTAMPTZ,
  
  -- Pricing
  amount DECIMAL(10,2),
  currency VARCHAR(3) DEFAULT 'USD',
  
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW(),
  
  UNIQUE(user_id)
);

CREATE INDEX idx_subscriptions_user ON subscriptions(user_id);
CREATE INDEX idx_subscriptions_status ON subscriptions(status);
CREATE INDEX idx_subscriptions_provider ON subscriptions(provider_subscription_id);
```

#### Subscription Service
```go
// backend/internal/services/subscription.go
func (s *SubscriptionService) CreateSubscription(userID, tier, paymentMethodID string) (*Subscription, error) {
    user, err := s.userRepo.GetByID(userID)
    if err != nil {
        return nil, err
    }
    
    // Get pricing
    price := s.getPricing(tier)
    
    // Create customer in payment provider
    customerID, err := s.paymentProvider.CreateCustomer(user.Email, user.Username)
    if err != nil {
        return nil, err
    }
    
    // Create subscription
    providerSub, err := s.paymentProvider.CreateSubscription(customerID, price, paymentMethodID)
    if err != nil {
        return nil, err
    }
    
    // Create database record
    subscription := &Subscription{
        UserID:                userID,
        Tier:                 tier,
        Status:               "active",
        Provider:             "stripe", // or midtrans
        ProviderSubscriptionID: providerSub.ID,
        ProviderCustomerID:    customerID,
        CurrentPeriodStart:    providerSub.CurrentPeriodStart,
        CurrentPeriodEnd:      providerSub.CurrentPeriodEnd,
        Amount:               price.Amount,
        Currency:             price.Currency,
    }
    
    created, err := s.subscriptionRepo.Create(subscription)
    if err != nil {
        // Rollback payment provider subscription
        s.paymentProvider.CancelSubscription(providerSub.ID)
        return nil, err
    }
    
    // Update user tier
    user.Tier = tier
    s.userRepo.Update(user)
    
    return created, nil
}

func (s *SubscriptionService) CancelSubscription(userID string) error {
    subscription, err := s.subscriptionRepo.GetByUserID(userID)
    if err != nil {
        return err
    }
    
    // Cancel at period end
    subscription.CancelAtPeriodEnd = true
    subscription.CanceledAt = time.Now()
    
    // Update in payment provider
    err = s.paymentProvider.UpdateSubscription(
        subscription.ProviderSubscriptionID,
        map[string]interface{}{
            "cancel_at_period_end": true,
        },
    )
    
    return s.subscriptionRepo.Update(subscription)
}

func (s *SubscriptionService) GetUserTier(userID string) string {
    subscription, err := s.subscriptionRepo.GetByUserID(userID)
    if err != nil || subscription.Status != "active" {
        return "free"
    }
    return subscription.Tier
}
```

### 2. Payment Provider Integration

#### Stripe Integration
```go
// backend/internal/payment/stripe.go
package payment

import (
    "github.com/stripe/stripe-go/v76"
    "github.com/stripe/stripe-go/v76/sub"
    "github.com/stripe/stripe-go/v76/customer"
)

type StripeProvider struct {
    client *stripe.Client
}

func (p *StripeProvider) CreateCustomer(email, name string) (string, error) {
    params := &stripe.CustomerParams{
        Email: stripe.String(email),
        Name:  stripe.String(name),
    }
    
    c, err := customer.New(params)
    if err != nil {
        return "", err
    }
    
    return c.ID, nil
}

func (p *StripeProvider) CreateSubscription(customerID string, price Price, paymentMethodID string) (*ProviderSubscription, error) {
    params := &stripe.SubscriptionParams{
        Customer: stripe.String(customerID),
        Items: []*stripe.SubscriptionItemsParams{
            {
                Price: stripe.String(price.ID),
            },
        },
        DefaultPaymentMethod: stripe.String(paymentMethodID),
    }
    
    s, err := sub.New(params)
    if err != nil {
        return nil, err
    }
    
    return &ProviderSubscription{
        ID:                s.ID,
        Status:            string(s.Status),
        CurrentPeriodStart: time.Unix(s.CurrentPeriodStart, 0),
        CurrentPeriodEnd:  time.Unix(s.CurrentPeriodEnd, 0),
    }, nil
}
```

#### Midtrans Integration (Indonesia)
```go
// backend/internal/payment/midtrans.go
package payment

import (
    "github.com/midtrans/midtrans-go"
    "github.com/midtrans/midtrans-go/coreapi"
)

type MidtransProvider struct {
    client coreapi.Client
}

func (p *MidtransProvider) CreateSubscription(customerID string, price Price) (*ProviderSubscription, error) {
    // Midtrans subscription setup
    // Implementation for Indonesian market
}
```

### 3. Feature Gating

#### Feature Checker
```go
// backend/internal/services/features.go
func (s *FeatureService) CanAccessFeature(userID, feature string) bool {
    tier := s.subscriptionService.GetUserTier(userID)
    
    features := map[string]map[string]bool{
        "unlimited_lab_time": {
            "free":    false,
            "premium":  true,
            "enterprise": true,
        },
        "multiple_instances": {
            "free":    false,
            "premium":  true,
            "enterprise": true,
        },
        "advanced_challenges": {
            "free":    false,
            "premium":  true,
            "enterprise": true,
        },
        "downloadable_vms": {
            "free":    false,
            "premium":  true,
            "enterprise": true,
        },
        "direct_messaging": {
            "free":    false,
            "premium":  true,
            "enterprise": true,
        },
        "exclusive_writeups": {
            "free":    false,
            "premium":  true,
            "enterprise": true,
        },
    }
    
    tierFeatures, exists := features[feature]
    if !exists {
        return false
    }
    
    allowed, exists := tierFeatures[tier]
    return exists && allowed
}

func (s *FeatureService) GetInstanceLimit(userID string) int {
    tier := s.subscriptionService.GetUserTier(userID)
    
    limits := map[string]int{
        "free":      3,
        "premium":   10,
        "enterprise": 50,
    }
    
    return limits[tier]
}

func (s *FeatureService) GetLabTimeLimit(userID string) (int, bool) {
    tier := s.subscriptionService.GetUserTier(userID)
    
    if tier == "premium" || tier == "enterprise" {
        return 0, true // Unlimited
    }
    
    // Free tier: 10 hours/month
    return 10 * 60 * 60, false // 10 hours in seconds
}
```

#### Usage Tracking
```sql
CREATE TABLE usage_tracking (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  resource_type VARCHAR(50) NOT NULL, -- 'lab_time', 'instances'
  amount INTEGER NOT NULL, -- seconds for lab_time, count for instances
  period_start TIMESTAMPTZ NOT NULL,
  period_end TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_usage_user_period ON usage_tracking(user_id, period_start, period_end);
```

### 4. Webhook Handlers

#### Stripe Webhooks
```go
// backend/internal/handlers/webhooks.go
func HandleStripeWebhook(c *fiber.Ctx) error {
    payload := c.Body()
    sigHeader := c.Get("Stripe-Signature")
    
    event, err := stripe.ConstructEvent(payload, sigHeader, webhookSecret)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid signature"})
    }
    
    switch event.Type {
    case "customer.subscription.created":
        s.handleSubscriptionCreated(event)
    case "customer.subscription.updated":
        s.handleSubscriptionUpdated(event)
    case "customer.subscription.deleted":
        s.handleSubscriptionDeleted(event)
    case "invoice.payment_succeeded":
        s.handlePaymentSucceeded(event)
    case "invoice.payment_failed":
        s.handlePaymentFailed(event)
    }
    
    return c.JSON(fiber.Map{"received": true})
}

func (s *WebhookService) handleSubscriptionUpdated(event stripe.Event) {
    var subscription stripe.Subscription
    json.Unmarshal(event.Data.Raw, &subscription)
    
    // Update subscription in database
    s.subscriptionService.UpdateFromProvider(subscription.ID, subscription)
}
```

### 5. Frontend Components

#### Subscription Page
```typescript
// frontend/app/settings/subscription/page.tsx
export default function SubscriptionPage() {
  const { data: subscription } = useQuery({
    queryKey: ['subscription'],
    queryFn: () => api.get('/api/subscription'),
  });
  
  const { mutate: createSubscription } = useMutation({
    mutationFn: (tier: string) => api.post('/api/subscription', { tier }),
  });
  
  return (
    <div className="container mx-auto py-8">
      <h1 className="text-3xl font-bold mb-8">Subscription</h1>
      
      {subscription?.status === 'active' ? (
        <CurrentSubscription subscription={subscription} />
      ) : (
        <PricingPlans onSelect={createSubscription} />
      )}
    </div>
  );
}
```

#### Pricing Plans
```typescript
// frontend/components/pricing-plans.tsx
export function PricingPlans({ onSelect }: { onSelect: (tier: string) => void }) {
  const plans = [
    {
      tier: 'free',
      name: 'Free',
      price: 0,
      features: [
        'Access to all learning content',
        '10 hours lab time/month',
        '3 active instances',
        'Basic challenges',
        'Community access',
      ],
    },
    {
      tier: 'premium',
      name: 'Premium',
      price: 15,
      currency: 'USD',
      features: [
        'Unlimited lab time',
        '10 active instances',
        'All challenges',
        'Priority instance spawning',
        'Downloadable VMs',
        'Exclusive write-ups',
        'Direct messaging',
        'Certificates',
      ],
    },
  ];
  
  return (
    <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
      {plans.map((plan) => (
        <div key={plan.tier} className="card">
          <h3 className="text-2xl font-bold">{plan.name}</h3>
          <div className="mt-4">
            <span className="text-4xl font-bold">${plan.price}</span>
            <span className="text-text-secondary">/month</span>
          </div>
          <ul className="mt-6 space-y-2">
            {plan.features.map((feature) => (
              <li key={feature} className="flex items-center gap-2">
                <Check className="text-accent-primary" />
                <span>{feature}</span>
              </li>
            ))}
          </ul>
          <Button
            className="w-full mt-6"
            onClick={() => onSelect(plan.tier)}
          >
            {plan.tier === 'free' ? 'Current Plan' : 'Upgrade'}
          </Button>
        </div>
      ))}
    </div>
  );
}
```

#### Feature Gate Component
```typescript
// frontend/components/feature-gate.tsx
export function FeatureGate({
  feature,
  children,
  fallback,
}: {
  feature: string;
  children: React.ReactNode;
  fallback?: React.ReactNode;
}) {
  const { data: canAccess } = useQuery({
    queryKey: ['feature', feature],
    queryFn: () => api.get(`/api/features/${feature}/check`),
  });
  
  if (!canAccess) {
    return fallback || <UpgradePrompt feature={feature} />;
  }
  
  return <>{children}</>;
}

function UpgradePrompt({ feature }: { feature: string }) {
  return (
    <div className="card border-accent-warning">
      <h3 className="font-semibold mb-2">Premium Feature</h3>
      <p className="text-text-secondary mb-4">
        This feature is available for Premium members.
      </p>
      <Link href="/settings/subscription">
        <Button>Upgrade to Premium</Button>
      </Link>
    </div>
  );
}
```

### 6. Usage Dashboard

```typescript
// frontend/app/settings/usage/page.tsx
export default function UsagePage() {
  const { data: usage } = useQuery({
    queryKey: ['usage'],
    queryFn: () => api.get('/api/usage'),
  });
  
  return (
    <div className="container mx-auto py-8">
      <h1 className="text-3xl font-bold mb-8">Usage</h1>
      
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="card">
          <h3 className="font-semibold mb-4">Lab Time</h3>
          <div className="space-y-2">
            <div className="flex justify-between">
              <span>Used this month</span>
              <span>{formatTime(usage.lab_time_used)}</span>
            </div>
            <div className="flex justify-between">
              <span>Limit</span>
              <span>
                {usage.lab_time_limit === 0
                  ? 'Unlimited'
                  : formatTime(usage.lab_time_limit)}
              </span>
            </div>
            <ProgressBar
              value={usage.lab_time_limit === 0
                ? 0
                : (usage.lab_time_used / usage.lab_time_limit) * 100}
            />
          </div>
        </div>
        
        <div className="card">
          <h3 className="font-semibold mb-4">Active Instances</h3>
          <div className="space-y-2">
            <div className="flex justify-between">
              <span>Current</span>
              <span>{usage.active_instances}</span>
            </div>
            <div className="flex justify-between">
              <span>Limit</span>
              <span>{usage.instance_limit}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
```

## Deliverables
- [ ] Subscription system
- [ ] Payment integration (Stripe/Midtrans)
- [ ] Subscription management
- [ ] Feature gating
- [ ] Usage tracking
- [ ] Webhook handlers
- [ ] Billing dashboard
- [ ] Pricing plans UI
- [ ] Upgrade/downgrade flows
- [ ] Usage limits enforcement

## Testing Checklist
- [ ] Create subscription
- [ ] Process payment
- [ ] Webhook handling
- [ ] Feature gating works
- [ ] Usage limits enforced
- [ ] Cancel subscription
- [ ] Upgrade/downgrade
- [ ] Payment failure handling
- [ ] Subscription renewal

## Next Phase
→ **Phase 7: Advanced Features & Scaling**

