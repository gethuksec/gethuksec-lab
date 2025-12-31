# Phase 4: Gamification & Leaderboard

**Duration**: Week 19-22 (4 weeks)  
**Goal**: Implement points system, leaderboard, achievements, badges, dan streak system

## Objectives
- ✅ Points system (challenge completion, bonuses)
- ✅ Leaderboard (global, category, time-based)
- ✅ Achievements & badges system
- ✅ Streak system (daily activity)
- ✅ Ranking tiers
- ✅ First blood bonuses
- ✅ Speed bonuses

## Tasks Breakdown

### 1. Points System

#### Points Calculation Service
```go
// backend/internal/services/points.go
func (s *PointsService) AwardPoints(userID, challengeID string, isFirstBlood bool, solveTime time.Duration) error {
    challenge, err := s.challengeRepo.GetByID(challengeID)
    if err != nil {
        return err
    }
    
    basePoints := challenge.Points
    
    // First blood bonus
    if isFirstBlood {
        basePoints += 50
    }
    
    // Speed bonus (if solved within 30 minutes)
    if solveTime < 30*time.Minute {
        basePoints += int(float64(basePoints) * 0.1) // 10% bonus
    }
    
    // Update user points
    user, err := s.userRepo.GetByID(userID)
    if err != nil {
        return err
    }
    
    user.Points += basePoints
    s.userRepo.Update(user)
    
    // Log points transaction
    s.logPointsTransaction(userID, challengeID, basePoints, "challenge_completion")
    
    return nil
}

func (s *PointsService) DeductPoints(userID string, amount int, reason string) error {
    user, err := s.userRepo.GetByID(userID)
    if err != nil {
        return err
    }
    
    if user.Points < amount {
        return errors.New("insufficient points")
    }
    
    user.Points -= amount
    s.userRepo.Update(user)
    
    s.logPointsTransaction(userID, "", -amount, reason)
    return nil
}
```

#### Points Transaction Log
```sql
CREATE TABLE points_transactions (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  amount INTEGER NOT NULL,
  reason VARCHAR(100),
  challenge_id UUID REFERENCES challenges(id),
  created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_points_transactions_user ON points_transactions(user_id, created_at DESC);
```

### 2. Leaderboard System

#### Leaderboard Materialized View
```sql
-- Refresh every 5 minutes
CREATE MATERIALIZED VIEW leaderboard AS
SELECT 
  u.id,
  u.username,
  u.avatar_url,
  u.points,
  ROW_NUMBER() OVER (ORDER BY u.points DESC, u.created_at ASC) as rank,
  COUNT(DISTINCT uca.challenge_id) as challenges_solved,
  u.streak_count,
  u.last_activity_at
FROM users u
LEFT JOIN user_challenge_attempts uca ON u.id = uca.user_id AND uca.solved = TRUE
WHERE u.deleted_at IS NULL
GROUP BY u.id, u.username, u.avatar_url, u.points, u.streak_count, u.last_activity_at
ORDER BY u.points DESC, u.created_at ASC;

CREATE UNIQUE INDEX ON leaderboard(id);

-- Refresh function
CREATE OR REPLACE FUNCTION refresh_leaderboard()
RETURNS void AS $$
BEGIN
  REFRESH MATERIALIZED VIEW CONCURRENTLY leaderboard;
END;
$$ LANGUAGE plpgsql;
```

#### Leaderboard Service
```go
// backend/internal/services/leaderboard.go
func (s *LeaderboardService) GetGlobalLeaderboard(limit, offset int) ([]LeaderboardEntry, error) {
    var entries []LeaderboardEntry
    
    err := s.db.Raw(`
        SELECT * FROM leaderboard
        ORDER BY rank ASC
        LIMIT ? OFFSET ?
    `, limit, offset).Scan(&entries).Error
    
    return entries, err
}

func (s *LeaderboardService) GetCategoryLeaderboard(categoryID string, limit, offset int) ([]LeaderboardEntry, error) {
    var entries []LeaderboardEntry
    
    err := s.db.Raw(`
        SELECT 
          u.id,
          u.username,
          u.avatar_url,
          COUNT(DISTINCT uca.challenge_id) as challenges_solved,
          SUM(c.points) as points
        FROM users u
        JOIN user_challenge_attempts uca ON u.id = uca.user_id AND uca.solved = TRUE
        JOIN challenges c ON uca.challenge_id = c.id
        JOIN modules m ON c.module_id = m.id
        WHERE m.category_id = ? AND u.deleted_at IS NULL
        GROUP BY u.id, u.username, u.avatar_url
        ORDER BY points DESC
        LIMIT ? OFFSET ?
    `, categoryID, limit, offset).Scan(&entries).Error
    
    return entries, err
}

func (s *LeaderboardService) GetUserRank(userID string) (int, error) {
    var rank int
    err := s.db.Raw(`
        SELECT rank FROM leaderboard WHERE id = ?
    `, userID).Scan(&rank).Error
    
    return rank, err
}
```

#### Leaderboard API
```go
// backend/internal/handlers/leaderboard.go
func GetGlobalLeaderboard(c *fiber.Ctx) error {
    period := c.Query("period", "all") // all, monthly, weekly
    limit := c.QueryInt("limit", 100)
    offset := c.QueryInt("offset", 0)
    
    entries, err := leaderboardService.GetGlobalLeaderboard(period, limit, offset)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.JSON(entries)
}
```

### 3. Achievements System

#### Achievements Table
```sql
CREATE TABLE achievements (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  slug VARCHAR(50) UNIQUE NOT NULL,
  title VARCHAR(100) NOT NULL,
  description TEXT,
  icon VARCHAR(50),
  type VARCHAR(20) CHECK (type IN ('category', 'skill', 'special', 'milestone')),
  criteria JSONB NOT NULL,
  points_reward INTEGER DEFAULT 0,
  is_hidden BOOLEAN DEFAULT FALSE,
  rarity VARCHAR(20) DEFAULT 'common',
  created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Example achievements
INSERT INTO achievements (slug, title, description, type, criteria, points_reward) VALUES
('first_blood', 'First Blood', 'Be the first to solve a challenge', 'special', 
 '{"type": "first_blood", "count": 1}', 100),
('category_master_web', 'Web App Master', 'Complete all Web App modules', 'category',
 '{"type": "category_complete", "category_id": "web-app"}', 500),
('streak_7', 'Week Warrior', 'Maintain a 7-day streak', 'milestone',
 '{"type": "streak", "days": 7}', 200);
```

#### Achievement Checker
```go
// backend/internal/services/achievements.go
func (s *AchievementService) CheckAchievements(userID string, eventType string, eventData map[string]interface{}) error {
    achievements, err := s.achievementRepo.GetByType(eventType)
    if err != nil {
        return err
    }
    
    for _, achievement := range achievements {
        if s.meetsCriteria(userID, achievement, eventData) {
            s.unlockAchievement(userID, achievement.ID)
        }
    }
    
    return nil
}

func (s *AchievementService) meetsCriteria(userID string, achievement Achievement, eventData map[string]interface{}) bool {
    criteria := achievement.Criteria
    
    switch criteria["type"] {
    case "first_blood":
        return eventData["is_first_blood"].(bool)
    case "category_complete":
        categoryID := criteria["category_id"].(string)
        return s.isCategoryComplete(userID, categoryID)
    case "streak":
        requiredDays := int(criteria["days"].(float64))
        user := s.userRepo.GetByID(userID)
        return user.StreakCount >= requiredDays
    }
    
    return false
}
```

### 4. Streak System

#### Streak Service
```go
// backend/internal/services/streak.go
func (s *StreakService) UpdateStreak(userID string) error {
    user, err := s.userRepo.GetByID(userID)
    if err != nil {
        return err
    }
    
    now := time.Now()
    
    // Check if last activity was yesterday
    if user.LastActivityAt != nil {
        lastActivity := *user.LastActivityAt
        daysSince := int(now.Sub(lastActivity).Hours() / 24)
        
        if daysSince == 1 {
            // Continue streak
            user.StreakCount++
        } else if daysSince > 1 {
            // Reset streak
            user.StreakCount = 1
        }
        // If daysSince == 0, same day, don't update
    } else {
        // First activity
        user.StreakCount = 1
    }
    
    user.LastActivityAt = &now
    return s.userRepo.Update(user)
}
```

### 5. Ranking Tiers

#### Tier Calculation
```go
// backend/internal/services/ranking.go
func (s *RankingService) CalculateTier(points int) string {
    if points >= 15001 {
        return "legend"
    } else if points >= 7001 {
        return "master"
    } else if points >= 3501 {
        return "expert"
    } else if points >= 1501 {
        return "professional"
    } else if points >= 501 {
        return "apprentice"
    }
    return "novice"
}

func (s *RankingService) UpdateUserRank(userID string) error {
    user, err := s.userRepo.GetByID(userID)
    if err != nil {
        return err
    }
    
    // Get rank from leaderboard
    rank, err := s.leaderboardService.GetUserRank(userID)
    if err != nil {
        return err
    }
    
    user.Rank = rank
    user.Tier = s.CalculateTier(user.Points)
    
    return s.userRepo.Update(user)
}
```

### 6. Frontend Components

#### Leaderboard Page
```typescript
// frontend/app/leaderboard/page.tsx
export default function LeaderboardPage() {
  const [period, setPeriod] = useState<'all' | 'monthly' | 'weekly'>('all');
  const { data: leaderboard } = useQuery({
    queryKey: ['leaderboard', period],
    queryFn: () => api.get(`/api/leaderboard/global?period=${period}`),
  });
  
  const { data: userRank } = useQuery({
    queryKey: ['user-rank'],
    queryFn: () => api.get('/api/leaderboard/me/rank'),
  });
  
  return (
    <div className="container mx-auto py-8">
      <div className="flex items-center justify-between mb-8">
        <h1 className="text-3xl font-bold">Global Leaderboard</h1>
        <div className="flex gap-2">
          <Button
            variant={period === 'all' ? 'primary' : 'ghost'}
            onClick={() => setPeriod('all')}
          >
            All Time
          </Button>
          <Button
            variant={period === 'monthly' ? 'primary' : 'ghost'}
            onClick={() => setPeriod('monthly')}
          >
            Monthly
          </Button>
          <Button
            variant={period === 'weekly' ? 'primary' : 'ghost'}
            onClick={() => setPeriod('weekly')}
          >
            Weekly
          </Button>
        </div>
      </div>
      
      <LeaderboardTable entries={leaderboard} userRank={userRank} />
    </div>
  );
}
```

#### Leaderboard Table
```typescript
// frontend/components/leaderboard-table.tsx
export function LeaderboardTable({ entries, userRank }: Props) {
  return (
    <div className="card">
      <table className="table">
        <thead>
          <tr>
            <th>Rank</th>
            <th>User</th>
            <th>Points</th>
            <th>Challenges</th>
            <th>Streak</th>
          </tr>
        </thead>
        <tbody>
          {entries.map((entry, index) => (
            <tr
              key={entry.id}
              className={entry.id === userRank?.id ? 'bg-bg-tertiary' : ''}
            >
              <td>
                {index === 0 && '🥇'}
                {index === 1 && '🥈'}
                {index === 2 && '🥉'}
                {index > 2 && entry.rank}
              </td>
              <td>
                <div className="flex items-center gap-2">
                  <Avatar src={entry.avatar_url} />
                  <span>{entry.username}</span>
                </div>
              </td>
              <td>{entry.points.toLocaleString()}</td>
              <td>{entry.challenges_solved}</td>
              <td>{entry.streak_count} days</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
```

#### Achievements Display
```typescript
// frontend/components/achievements-display.tsx
export function AchievementsDisplay({ userId }: { userId: string }) {
  const { data: achievements } = useQuery({
    queryKey: ['achievements', userId],
    queryFn: () => api.get(`/api/users/${userId}/achievements`),
  });
  
  return (
    <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
      {achievements.map((achievement) => (
        <div key={achievement.id} className="card text-center">
          <div className="text-4xl mb-2">{achievement.icon}</div>
          <h3 className="font-semibold">{achievement.title}</h3>
          <p className="text-text-secondary text-sm">{achievement.description}</p>
          <Badge rarity={achievement.rarity} className="mt-2">
            {achievement.rarity}
          </Badge>
        </div>
      ))}
    </div>
  );
}
```

## Deliverables
- [ ] Points system implementation
- [ ] Points transaction logging
- [ ] Leaderboard (global, category, time-based)
- [ ] Achievements system
- [ ] Achievement unlocking logic
- [ ] Streak system
- [ ] Ranking tiers
- [ ] First blood detection
- [ ] Speed bonus calculation
- [ ] Leaderboard UI
- [ ] Achievements display
- [ ] User stats dashboard

## Testing Checklist
- [ ] Points awarded on challenge completion
- [ ] First blood bonus applied
- [ ] Speed bonus calculated correctly
- [ ] Leaderboard updates correctly
- [ ] Achievements unlock when criteria met
- [ ] Streak updates daily
- [ ] Ranking tiers calculated correctly
- [ ] Points deducted for hints

## Next Phase
→ **Phase 5: Community Features**

