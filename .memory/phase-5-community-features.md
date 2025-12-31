# Phase 5: Community Features

**Duration**: Week 23-28 (6 weeks)  
**Goal**: Implement forum/discussion system, write-ups, user profiles, social features, dan content moderation

## Objectives
- ✅ Forum/Discussion system
- ✅ Write-ups system
- ✅ User profiles & social features
- ✅ Comments & replies (nested)
- ✅ Voting system (upvote/downvote)
- ✅ Content moderation tools
- ✅ Search functionality
- ✅ Tags system

## Tasks Breakdown

### 1. Forum/Discussion System

#### Posts Table
```sql
-- database/migrations/005_forum.sql
CREATE TABLE posts (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  module_id UUID REFERENCES modules(id) ON DELETE SET NULL,
  challenge_id UUID REFERENCES challenges(id) ON DELETE SET NULL,
  type VARCHAR(20) DEFAULT 'discussion' 
    CHECK (type IN ('discussion', 'writeup', 'question', 'announcement')),
  title VARCHAR(200) NOT NULL,
  content TEXT NOT NULL, -- Markdown
  tags TEXT[],
  upvotes INTEGER DEFAULT 0,
  downvotes INTEGER DEFAULT 0,
  views INTEGER DEFAULT 0,
  is_pinned BOOLEAN DEFAULT FALSE,
  is_locked BOOLEAN DEFAULT FALSE,
  is_deleted BOOLEAN DEFAULT FALSE,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_posts_user ON posts(user_id);
CREATE INDEX idx_posts_type ON posts(type);
CREATE INDEX idx_posts_tags ON posts USING GIN(tags);
CREATE INDEX idx_posts_created ON posts(created_at DESC);
CREATE INDEX idx_posts_score ON posts((upvotes - downvotes) DESC);

-- Full-text search
CREATE INDEX idx_posts_search ON posts USING GIN(to_tsvector('english', title || ' ' || content));
```

#### Comments Table (Nested)
```sql
CREATE TABLE comments (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  post_id UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  parent_id UUID REFERENCES comments(id) ON DELETE CASCADE,
  content TEXT NOT NULL,
  upvotes INTEGER DEFAULT 0,
  downvotes INTEGER DEFAULT 0,
  is_deleted BOOLEAN DEFAULT FALSE,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_comments_post ON comments(post_id, created_at);
CREATE INDEX idx_comments_user ON comments(user_id);
CREATE INDEX idx_comments_parent ON comments(parent_id);
```

#### Post Votes Table
```sql
CREATE TABLE post_votes (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  post_id UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  vote_type VARCHAR(10) CHECK (vote_type IN ('upvote', 'downvote')),
  created_at TIMESTAMPTZ DEFAULT NOW(),
  UNIQUE(post_id, user_id)
);
```

### 2. Backend API

#### Posts Handlers
```go
// backend/internal/handlers/posts.go
func GetPosts(c *fiber.Ctx) error {
    filters := PostFilters{
        Type:       c.Query("type"),
        CategoryID: c.Query("category_id"),
        ModuleID:   c.Query("module_id"),
        ChallengeID: c.Query("challenge_id"),
        Tags:       c.Query("tags"),
        Search:     c.Query("search"),
        Sort:       c.Query("sort", "recent"), // recent, popular, trending
    }
    
    posts, err := postService.GetPosts(filters, c.QueryInt("limit", 20), c.QueryInt("offset", 0))
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.JSON(posts)
}

func GetPost(c *fiber.Ctx) error {
    postID := c.Params("id")
    
    post, err := postService.GetByID(postID)
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "Not found"})
    }
    
    // Increment views
    postService.IncrementViews(postID)
    
    return c.JSON(post)
}

func CreatePost(c *fiber.Ctx) error {
    userID := c.Locals("userID").(string)
    
    var req CreatePostRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
    }
    
    post, err := postService.CreatePost(userID, req)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.Status(201).JSON(post)
}

func VotePost(c *fiber.Ctx) error {
    userID := c.Locals("userID").(string)
    postID := c.Params("id")
    
    var req struct {
        VoteType string `json:"vote_type"` // "upvote" or "downvote"
    }
    c.BodyParser(&req)
    
    err := postService.VotePost(userID, postID, req.VoteType)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.JSON(fiber.Map{"success": true})
}
```

#### Comments Handlers
```go
// backend/internal/handlers/comments.go
func GetComments(c *fiber.Ctx) error {
    postID := c.Params("post_id")
    
    comments, err := commentService.GetByPostID(postID)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    
    // Build nested structure
    nested := commentService.BuildNestedTree(comments)
    
    return c.JSON(nested)
}

func CreateComment(c *fiber.Ctx) error {
    userID := c.Locals("userID").(string)
    postID := c.Params("post_id")
    
    var req struct {
        Content  string `json:"content"`
        ParentID *string `json:"parent_id"` // Optional, for replies
    }
    c.BodyParser(&req)
    
    comment, err := commentService.CreateComment(userID, postID, req.Content, req.ParentID)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.Status(201).JSON(comment)
}
```

### 3. Write-ups System

#### Write-up Service
```go
// backend/internal/services/writeup.go
func (s *WriteupService) CreateWriteup(userID, challengeID string, content string) (*Post, error) {
    // Check if user solved the challenge
    solved, err := s.attemptRepo.IsSolved(userID, challengeID)
    if err != nil || !solved {
        return nil, errors.New("must solve challenge before writing write-up")
    }
    
    challenge, err := s.challengeRepo.GetByID(challengeID)
    if err != nil {
        return nil, err
    }
    
    post := &Post{
        UserID:     userID,
        ChallengeID: &challengeID,
        ModuleID:    &challenge.ModuleID,
        Type:       "writeup",
        Title:      fmt.Sprintf("Write-up: %s", challenge.Title),
        Content:    content,
        Tags:       []string{"writeup", challenge.Slug},
    }
    
    created, err := s.postRepo.Create(post)
    if err != nil {
        return nil, err
    }
    
    // Award points for write-up
    s.pointsService.AwardPoints(userID, "", false, 0, "writeup_contribution", 50)
    
    return created, nil
}

func (s *WriteupService) GetFeaturedWriteups(limit int) ([]Post, error) {
    return s.postRepo.GetFeaturedWriteups(limit)
}
```

### 4. User Profiles

#### Profile Service
```go
// backend/internal/services/profile.go
func (s *ProfileService) GetProfile(userID string) (*UserProfile, error) {
    user, err := s.userRepo.GetByID(userID)
    if err != nil {
        return nil, err
    }
    
    // Get stats
    stats := s.getUserStats(userID)
    
    // Get achievements
    achievements := s.achievementRepo.GetByUserID(userID)
    
    // Get recent activity
    activity := s.getRecentActivity(userID, 10)
    
    return &UserProfile{
        User:        user,
        Stats:       stats,
        Achievements: achievements,
        RecentActivity: activity,
    }, nil
}

func (s *ProfileService) getUserStats(userID string) *UserStats {
    return &UserStats{
        TotalPoints:      s.userRepo.GetPoints(userID),
        ChallengesSolved: s.attemptRepo.GetSolvedCount(userID),
        ModulesCompleted: s.progressRepo.GetCompletedCount(userID),
        StreakCount:       s.userRepo.GetStreakCount(userID),
        Rank:             s.leaderboardService.GetUserRank(userID),
        WriteupsCount:     s.postRepo.GetWriteupsCount(userID),
        AvgSolveTime:      s.attemptRepo.GetAvgSolveTime(userID),
    }
}
```

### 5. Frontend Components

#### Forum Page
```typescript
// frontend/app/forum/page.tsx
export default function ForumPage() {
  const [filters, setFilters] = useState({
    type: 'all',
    category: null,
    search: '',
  });
  
  const { data: posts } = useQuery({
    queryKey: ['posts', filters],
    queryFn: () => api.get('/api/posts', { params: filters }),
  });
  
  return (
    <div className="container mx-auto py-8">
      <div className="flex items-center justify-between mb-8">
        <h1 className="text-3xl font-bold">Forum</h1>
        <Link href="/forum/new">
          <Button>New Post</Button>
        </Link>
      </div>
      
      <ForumFilters filters={filters} onChange={setFilters} />
      
      <div className="space-y-4 mt-6">
        {posts.map((post) => (
          <PostCard key={post.id} post={post} />
        ))}
      </div>
    </div>
  );
}
```

#### Post Card
```typescript
// frontend/components/post-card.tsx
export function PostCard({ post }: { post: Post }) {
  const { user } = useAuth();
  const { mutate: vote } = useMutation({
    mutationFn: (voteType: 'upvote' | 'downvote') =>
      api.post(`/api/posts/${post.id}/vote`, { vote_type: voteType }),
  });
  
  return (
    <div className="card">
      <div className="flex gap-4">
        <div className="flex flex-col items-center gap-2">
          <button onClick={() => vote('upvote')}>
            <ArrowUp className={post.user_vote === 'upvote' ? 'text-accent-primary' : ''} />
          </button>
          <span className="font-mono">{post.upvotes - post.downvotes}</span>
          <button onClick={() => vote('downvote')}>
            <ArrowDown className={post.user_vote === 'downvote' ? 'text-accent-danger' : ''} />
          </button>
        </div>
        
        <div className="flex-1">
          <div className="flex items-center gap-2 mb-2">
            <Badge type={post.type}>{post.type}</Badge>
            {post.is_pinned && <Badge>Pinned</Badge>}
          </div>
          
          <Link href={`/forum/${post.id}`}>
            <h3 className="text-xl font-semibold hover:text-accent-primary">
              {post.title}
            </h3>
          </Link>
          
          <div className="flex items-center gap-4 mt-2 text-text-secondary text-sm">
            <span>by {post.author.username}</span>
            <span>{formatDistanceToNow(new Date(post.created_at))} ago</span>
            <span>{post.views} views</span>
            <span>{post.comments_count} comments</span>
          </div>
          
          <div className="flex gap-2 mt-2">
            {post.tags.map((tag) => (
              <Tag key={tag}>{tag}</Tag>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
```

#### Post Detail Page
```typescript
// frontend/app/forum/[id]/page.tsx
export default function PostDetailPage({ params }: { params: { id: string } }) {
  const { data: post } = useQuery({
    queryKey: ['post', params.id],
    queryFn: () => api.get(`/api/posts/${params.id}`),
  });
  
  const { data: comments } = useQuery({
    queryKey: ['comments', params.id],
    queryFn: () => api.get(`/api/posts/${params.id}/comments`),
  });
  
  return (
    <div className="container mx-auto py-8">
      <PostHeader post={post} />
      
      <div className="card mt-6">
        <MarkdownRenderer content={post.content} />
      </div>
      
      <div className="mt-8">
        <h2 className="text-2xl font-bold mb-4">Comments</h2>
        <CommentTree comments={comments} postId={post.id} />
      </div>
    </div>
  );
}
```

#### Comment Tree
```typescript
// frontend/components/comment-tree.tsx
export function CommentTree({ comments, postId }: { comments: Comment[], postId: string }) {
  const { mutate: createComment } = useMutation({
    mutationFn: (data: CreateCommentData) =>
      api.post(`/api/posts/${postId}/comments`, data),
  });
  
  return (
    <div className="space-y-4">
      {comments.map((comment) => (
        <CommentItem
          key={comment.id}
          comment={comment}
          onReply={(content) => createComment({ content, parent_id: comment.id })}
        />
      ))}
    </div>
  );
}

function CommentItem({ comment, onReply }: Props) {
  return (
    <div className="card">
      <div className="flex items-start gap-4">
        <Avatar src={comment.author.avatar_url} />
        <div className="flex-1">
          <div className="flex items-center gap-2">
            <span className="font-semibold">{comment.author.username}</span>
            <span className="text-text-secondary text-sm">
              {formatDistanceToNow(new Date(comment.created_at))} ago
            </span>
          </div>
          <p className="mt-2">{comment.content}</p>
          <button
            onClick={() => onReply('')}
            className="text-sm text-accent-secondary mt-2"
          >
            Reply
          </button>
        </div>
      </div>
      
      {comment.replies && comment.replies.length > 0 && (
        <div className="ml-12 mt-4 space-y-4">
          {comment.replies.map((reply) => (
            <CommentItem key={reply.id} comment={reply} onReply={onReply} />
          ))}
        </div>
      )}
    </div>
  );
}
```

### 6. Content Moderation

#### Moderation Service
```go
// backend/internal/services/moderation.go
func (s *ModerationService) ModeratePost(postID string, action string, reason string) error {
    post, err := s.postRepo.GetByID(postID)
    if err != nil {
        return err
    }
    
    switch action {
    case "delete":
        post.IsDeleted = true
    case "lock":
        post.IsLocked = true
    case "pin":
        post.IsPinned = true
    case "unpin":
        post.IsPinned = false
    }
    
    // Log moderation action
    s.logModerationAction(postID, action, reason)
    
    return s.postRepo.Update(post)
}
```

## Deliverables
- [ ] Forum/Discussion system
- [ ] Posts CRUD
- [ ] Comments system (nested)
- [ ] Voting system (upvote/downvote)
- [ ] Write-ups system
- [ ] User profiles
- [ ] Search functionality
- [ ] Tags system
- [ ] Content moderation tools
- [ ] Featured write-ups
- [ ] Recent activity feed

## Testing Checklist
- [ ] Create post
- [ ] View posts with filters
- [ ] Vote on post
- [ ] Create comment
- [ ] Reply to comment (nested)
- [ ] Search posts
- [ ] Filter by tags
- [ ] Create write-up (only if challenge solved)
- [ ] Moderate post (admin)
- [ ] Pin/unpin post

## Next Phase
→ **Phase 6: Premium Features & Monetization**

