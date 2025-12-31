# Phase 3: Lab Environment System

**Duration**: Week 13-18 (6 weeks)  
**Goal**: Implement Docker container orchestration, instance spawning, network isolation, dan auto-cleanup

## Objectives
- ✅ Docker container orchestration
- ✅ Instance spawning & management
- ✅ Network isolation & security
- ✅ Auto-cleanup system
- ✅ Instance status monitoring
- ✅ Resource limits enforcement
- ✅ Connection info management

## Tasks Breakdown

### 1. Docker Infrastructure

#### Docker Client Setup
```go
// backend/internal/docker/client.go
package docker

import (
    "github.com/docker/docker/client"
    "context"
)

type Client struct {
    cli *client.Client
    ctx context.Context
}

func NewClient() (*Client, error) {
    cli, err := client.NewClientWithOpts(
        client.FromEnv,
        client.WithAPIVersionNegotiation(),
    )
    if err != nil {
        return nil, err
    }
    
    return &Client{
        cli: cli,
        ctx: context.Background(),
    }, nil
}
```

#### Container Spawning Service
```go
// backend/internal/services/instance.go
func (s *InstanceService) SpawnInstance(userID, challengeID string) (*LabInstance, error) {
    // 1. Get challenge config
    challenge, err := s.challengeRepo.GetByID(challengeID)
    if err != nil {
        return nil, err
    }
    
    // 2. Check user limits (free tier: 3 instances)
    activeCount := s.instanceRepo.CountActiveByUser(userID)
    if activeCount >= s.getUserLimit(userID) {
        return nil, errors.New("instance limit reached")
    }
    
    // 3. Create container
    container, err := s.dockerClient.CreateContainer(docker.CreateContainerOptions{
        Config: &docker.Config{
            Image: fmt.Sprintf("%s:%s", challenge.DockerImage, challenge.DockerTag),
            Labels: map[string]string{
                "user.id":      userID,
                "challenge.id": challengeID,
            },
        },
        HostConfig: &docker.HostConfig{
            Memory:     512 * 1024 * 1024, // 512MB
            CPUQuota:  50000,              // 50% CPU
            Privileged: false,
            ReadonlyRootfs: true,
            SecurityOpt: []string{
                "no-new-privileges:true",
            },
            CapDrop: []string{"ALL"},
        },
    })
    
    // 4. Start container
    err = s.dockerClient.StartContainer(container.ID, nil)
    
    // 5. Get connection info
    ports := s.getPortMappings(container.ID, challenge.PortMappings)
    ip := s.getContainerIP(container.ID)
    
    // 6. Create database record
    instance := &LabInstance{
        UserID:      userID,
        ChallengeID: challengeID,
        ContainerID: container.ID,
        Status:      "running",
        IPAddress:   ip,
        Ports:       ports,
        StartedAt:   time.Now(),
        ExpiresAt:   time.Now().Add(2 * time.Hour),
    }
    
    return s.instanceRepo.Create(instance)
}
```

### 2. Network Isolation

#### Network Policy (Kubernetes)
```yaml
# infrastructure/k8s/network-policy.yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: instance-isolation
spec:
  podSelector:
    matchLabels:
      type: user-instance
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: gethuksec-api
  egress:
  - to:
    - podSelector:
        matchLabels:
          app: gethuksec-api
  # No internet access by default
```

#### Docker Network Setup
```go
// backend/internal/docker/network.go
func (c *Client) CreateIsolatedNetwork(userID string) (string, error) {
    network, err := c.cli.NetworkCreate(c.ctx, fmt.Sprintf("user-%s", userID), types.NetworkCreate{
        Driver: "bridge",
        IPAM: &network.IPAM{
            Config: []network.IPAMConfig{
                {
                    Subnet: fmt.Sprintf("10.%d.0.0/16", hashUserID(userID)),
                },
            },
        },
        Options: map[string]string{
            "com.docker.network.bridge.enable_icc": "false",
        },
    })
    
    return network.ID, err
}
```

### 3. Instance Management API

#### Instance Handlers
```go
// backend/internal/handlers/instances.go
func SpawnInstance(c *fiber.Ctx) error {
    userID := c.Locals("userID").(string)
    challengeID := c.Params("challenge_id")
    
    instance, err := instanceService.SpawnInstance(userID, challengeID)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.JSON(instance)
}

func GetInstanceStatus(c *fiber.Ctx) error {
    instanceID := c.Params("id")
    userID := c.Locals("userID").(string)
    
    instance, err := instanceService.GetByID(instanceID)
    if err != nil || instance.UserID != userID {
        return c.Status(404).JSON(fiber.Map{"error": "Not found"})
    }
    
    // Update status from Docker
    status := instanceService.GetContainerStatus(instance.ContainerID)
    instance.Status = status
    
    return c.JSON(instance)
}

func TerminateInstance(c *fiber.Ctx) error {
    instanceID := c.Params("id")
    userID := c.Locals("userID").(string)
    
    err := instanceService.TerminateInstance(instanceID, userID)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.JSON(fiber.Map{"success": true})
}

func ExtendInstance(c *fiber.Ctx) error {
    instanceID := c.Params("id")
    userID := c.Locals("userID").(string)
    
    instance, err := instanceService.ExtendInstance(instanceID, userID, 1*time.Hour)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.JSON(instance)
}
```

### 4. Auto-Cleanup System

#### Cleanup Worker
```go
// backend/internal/workers/cleanup.go
func (w *CleanupWorker) Start() {
    ticker := time.NewTicker(5 * time.Minute)
    defer ticker.Stop()
    
    for range ticker.C {
        w.cleanupExpiredInstances()
    }
}

func (w *CleanupWorker) cleanupExpiredInstances() {
    instances, err := w.instanceRepo.GetExpired()
    if err != nil {
        log.Error().Err(err).Msg("Failed to get expired instances")
        return
    }
    
    for _, instance := range instances {
        // Stop container
        err := w.dockerClient.StopContainer(instance.ContainerID, 10)
        if err != nil {
            log.Error().Err(err).Str("container_id", instance.ContainerID).Msg("Failed to stop container")
        }
        
        // Remove container
        err = w.dockerClient.RemoveContainer(docker.RemoveContainerOptions{
            ID:    instance.ContainerID,
            Force: true,
        })
        
        // Update database
        instance.Status = "terminated"
        instance.TerminatedAt = time.Now()
        w.instanceRepo.Update(instance)
        
        log.Info().
            Str("container_id", instance.ContainerID).
            Str("user_id", instance.UserID).
            Msg("Cleaned up expired instance")
    }
}
```

### 5. Resource Monitoring

#### Resource Usage Tracking
```go
// backend/internal/services/monitoring.go
func (s *MonitoringService) GetResourceUsage(containerID string) (*ResourceUsage, error) {
    stats, err := s.dockerClient.ContainerStats(containerID, false)
    if err != nil {
        return nil, err
    }
    
    return &ResourceUsage{
        CPUPercent:    calculateCPUPercent(stats),
        MemoryUsage:  stats.MemoryStats.Usage,
        MemoryLimit:  stats.MemoryStats.Limit,
        NetworkRx:    stats.Networks["eth0"].RxBytes,
        NetworkTx:    stats.Networks["eth0"].TxBytes,
    }, nil
}

func (s *MonitoringService) CheckAbuse(containerID string) bool {
    usage, err := s.GetResourceUsage(containerID)
    if err != nil {
        return false
    }
    
    // Check for crypto mining patterns
    if usage.CPUPercent > 90 && usage.MemoryUsage > usage.MemoryLimit*0.9 {
        return true
    }
    
    return false
}
```

### 6. Frontend Components

#### Instance Controls
```typescript
// frontend/components/instance-controls.tsx
export function InstanceControls({ instance, challenge }: Props) {
  const { mutate: spawnInstance } = useMutation({
    mutationFn: () => api.post(`/api/labs/spawn`, { challenge_id: challenge.id }),
  });
  
  const { mutate: terminateInstance } = useMutation({
    mutationFn: () => api.delete(`/api/labs/${instance.id}/terminate`),
  });
  
  if (!instance) {
    return (
      <div className="card">
        <h3>Instance Status</h3>
        <p className="text-text-secondary">No active instance</p>
        <Button onClick={() => spawnInstance()}>Spawn Instance</Button>
      </div>
    );
  }
  
  return (
    <div className="card">
      <div className="flex items-center justify-between">
        <div>
          <h3>Instance Status</h3>
          <StatusBadge status={instance.status} />
        </div>
        <Button variant="danger" onClick={() => terminateInstance()}>
          Terminate
        </Button>
      </div>
      
      <div className="mt-4 space-y-2">
        <div>
          <span className="text-text-secondary">IP:</span>
          <code className="ml-2">{instance.ip_address}</code>
        </div>
        <div>
          <span className="text-text-secondary">Ports:</span>
          <div className="mt-1">
            {Object.entries(instance.ports).map(([container, host]) => (
              <div key={container}>
                <code>{container} → {host}</code>
              </div>
            ))}
          </div>
        </div>
        <div>
          <span className="text-text-secondary">Expires in:</span>
          <CountdownTimer expiresAt={instance.expires_at} />
        </div>
      </div>
      
      <Button variant="ghost" onClick={() => extendInstance()}>
        Extend (+1 hour)
      </Button>
    </div>
  );
}
```

### 7. Kubernetes Deployment (Production)

#### Instance Deployment Template
```yaml
# infrastructure/k8s/instance-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: user-instance
spec:
  replicas: 0  # Scale to zero, spawn on demand
  template:
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
      containers:
      - name: challenge
        image: "{{ .Values.dockerImage }}"
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities:
            drop:
            - ALL
```

## Deliverables
- [ ] Docker client integration
- [ ] Container spawning service
- [ ] Instance management API
- [ ] Network isolation
- [ ] Auto-cleanup worker
- [ ] Resource monitoring
- [ ] Instance controls UI
- [ ] Connection info display
- [ ] Extension functionality
- [ ] Abuse detection
- [ ] Kubernetes manifests (optional)

## Testing Checklist
- [ ] Spawn instance successfully
- [ ] Instance appears in database
- [ ] Container starts correctly
- [ ] Connection info is accurate
- [ ] Instance expires and auto-cleans
- [ ] Resource limits enforced
- [ ] Multiple instances per user (within limit)
- [ ] Terminate instance works
- [ ] Extend instance works
- [ ] Network isolation works

## Security Considerations
- [ ] Containers run as non-root
- [ ] Read-only root filesystem
- [ ] All capabilities dropped
- [ ] Network isolation between instances
- [ ] Resource limits enforced
- [ ] No privileged mode
- [ ] Regular security scanning of images

## Next Phase
→ **Phase 4: Gamification & Leaderboard**

