# Phase 2: Learning System Foundation

**Duration**: Week 7-12 (6 weeks)  
**Goal**: Implement categories, modules, challenges system, content management, dan progress tracking

## Objectives
- ✅ Categories system
- ✅ Modules system (CRUD)
- ✅ Challenges system (CRUD)
- ✅ Content management (theory content, markdown)
- ✅ Progress tracking (user progress per module/challenge)
- ✅ Learning paths navigation
- ✅ Module detail pages
- ✅ Challenge detail pages

## Tasks Breakdown

### 1. Database Schema (Categories, Modules, Challenges)

#### Categories Table
```sql
-- database/migrations/002_categories_modules.sql
CREATE TABLE categories (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  slug VARCHAR(50) UNIQUE NOT NULL,
  title VARCHAR(100) NOT NULL,
  description TEXT,
  icon VARCHAR(50),
  color VARCHAR(7),
  order_index INTEGER DEFAULT 0,
  is_active BOOLEAN DEFAULT TRUE,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Seed data
INSERT INTO categories (slug, title, description, icon, color, order_index) VALUES
('web-app', 'OWASP Web Application Top 10', 'Web application security vulnerabilities', 'globe', '#10B981', 1),
('api-security', 'OWASP API Security Top 10', 'API security vulnerabilities', 'code', '#3B82F6', 2),
('mobile', 'OWASP Mobile Top 10', 'Mobile application security', 'smartphone', '#8B5CF6', 3),
('llm', 'OWASP LLM Top 10', 'Large Language Model security', 'brain', '#F59E0B', 4);
```

#### Modules Table
```sql
CREATE TABLE modules (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  category_id UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
  slug VARCHAR(100) UNIQUE NOT NULL,
  title VARCHAR(200) NOT NULL,
  description TEXT,
  difficulty VARCHAR(20) CHECK (difficulty IN ('easy', 'medium', 'hard', 'insane')),
  estimated_minutes INTEGER DEFAULT 120,
  order_index INTEGER DEFAULT 0,
  theory_content TEXT, -- Markdown
  objectives JSONB DEFAULT '[]'::jsonb,
  prerequisites JSONB DEFAULT '[]'::jsonb,
  resources JSONB DEFAULT '[]'::jsonb,
  is_published BOOLEAN DEFAULT FALSE,
  author_id UUID REFERENCES users(id),
  views INTEGER DEFAULT 0,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_modules_category ON modules(category_id);
CREATE INDEX idx_modules_slug ON modules(slug);
CREATE INDEX idx_modules_published ON modules(is_published, order_index);
```

#### Challenges Table
```sql
CREATE TABLE challenges (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  module_id UUID NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
  slug VARCHAR(100) UNIQUE NOT NULL,
  title VARCHAR(200) NOT NULL,
  description TEXT NOT NULL,
  difficulty VARCHAR(20) CHECK (difficulty IN ('easy', 'medium', 'hard', 'insane')),
  points INTEGER NOT NULL,
  docker_image VARCHAR(255),
  docker_tag VARCHAR(50) DEFAULT 'latest',
  port_mappings JSONB DEFAULT '[]'::jsonb,
  environment_vars JSONB DEFAULT '{}'::jsonb,
  flag VARCHAR(255) NOT NULL, -- Encrypted at rest
  hints JSONB DEFAULT '[]'::jsonb,
  solution TEXT, -- Markdown
  solves INTEGER DEFAULT 0,
  attempts INTEGER DEFAULT 0,
  avg_solve_time INTEGER,
  first_blood_user_id UUID REFERENCES users(id),
  first_blood_at TIMESTAMPTZ,
  order_index INTEGER DEFAULT 0,
  is_active BOOLEAN DEFAULT TRUE,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_challenges_module ON challenges(module_id);
CREATE INDEX idx_challenges_slug ON challenges(slug);
CREATE INDEX idx_challenges_active ON challenges(is_active, order_index);
```

#### User Progress Tables
```sql
CREATE TABLE user_module_progress (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  module_id UUID NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
  status VARCHAR(20) DEFAULT 'not_started' 
    CHECK (status IN ('not_started', 'in_progress', 'completed')),
  score INTEGER DEFAULT 0,
  started_at TIMESTAMPTZ,
  completed_at TIMESTAMPTZ,
  last_accessed_at TIMESTAMPTZ DEFAULT NOW(),
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW(),
  UNIQUE(user_id, module_id)
);

CREATE TABLE user_challenge_attempts (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  challenge_id UUID NOT NULL REFERENCES challenges(id) ON DELETE CASCADE,
  solved BOOLEAN DEFAULT FALSE,
  submitted_flag VARCHAR(255),
  is_correct BOOLEAN,
  hints_used INTEGER DEFAULT 0,
  hint_cost INTEGER DEFAULT 0,
  time_taken INTEGER,
  solved_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_attempts_user_challenge_solved 
  ON user_challenge_attempts(user_id, challenge_id) 
  WHERE solved = TRUE;
```

### 2. Backend API Endpoints

#### Categories Handlers
```go
// backend/internal/handlers/categories.go
func GetCategories(c *fiber.Ctx) error {
    categories, err := categoryService.GetAll()
    return c.JSON(categories)
}

func GetCategory(c *fiber.Ctx) error {
    slug := c.Params("slug")
    category, err := categoryService.GetBySlug(slug)
    return c.JSON(category)
}
```

#### Modules Handlers
```go
// backend/internal/handlers/modules.go
func GetModules(c *fiber.Ctx) error {
    categoryID := c.Query("category_id")
    modules, err := moduleService.GetByCategory(categoryID)
    return c.JSON(modules)
}

func GetModule(c *fiber.Ctx) error {
    slug := c.Params("slug")
    module, err := moduleService.GetBySlug(slug)
    return c.JSON(module)
}

func StartModule(c *fiber.Ctx) error {
    userID := c.Locals("userID").(string)
    moduleID := c.Params("id")
    
    progress, err := progressService.StartModule(userID, moduleID)
    return c.JSON(progress)
}
```

#### Challenges Handlers
```go
// backend/internal/handlers/challenges.go
func GetChallenge(c *fiber.Ctx) error {
    slug := c.Params("slug")
    challenge, err := challengeService.GetBySlug(slug)
    return c.JSON(challenge)
}

func SubmitFlag(c *fiber.Ctx) error {
    userID := c.Locals("userID").(string)
    challengeID := c.Params("id")
    
    var req struct {
        Flag string `json:"flag"`
    }
    c.BodyParser(&req)
    
    result, err := challengeService.SubmitFlag(userID, challengeID, req.Flag)
    return c.JSON(result)
}
```

### 3. Frontend Components

#### Category Card
```typescript
// frontend/components/category-card.tsx
export function CategoryCard({ category }: { category: Category }) {
  return (
    <div className="card module-card">
      <div className="flex items-center gap-4">
        <div className="text-4xl">{category.icon}</div>
        <div>
          <h3 className="text-xl font-semibold">{category.title}</h3>
          <p className="text-text-secondary">{category.description}</p>
        </div>
      </div>
      <Link href={`/categories/${category.slug}`}>
        <Button>View Modules</Button>
      </Link>
    </div>
  );
}
```

#### Module Card
```typescript
// frontend/components/module-card.tsx
export function ModuleCard({ module, progress }: ModuleCardProps) {
  const progressPercent = (progress?.score || 0) / 100;
  
  return (
    <div className="card module-card">
      <div className="flex items-start gap-4">
        <Badge difficulty={module.difficulty} />
        <div className="flex-1">
          <h3>{module.title}</h3>
          <p className="text-text-secondary">{module.description}</p>
          <ProgressBar value={progressPercent} />
          <div className="flex items-center gap-4 mt-2">
            <span>⏱️ {module.estimated_minutes} min</span>
            <span>🎯 {module.challenges_count} challenges</span>
          </div>
        </div>
      </div>
      <Link href={`/modules/${module.slug}`}>
        <Button>Continue</Button>
      </Link>
    </div>
  );
}
```

#### Module Detail Page
```typescript
// frontend/app/modules/[slug]/page.tsx
export default async function ModulePage({ params }: { params: { slug: string } }) {
  const module = await getModule(params.slug);
  const challenges = await getModuleChallenges(module.id);
  const progress = await getUserProgress(module.id);
  
  return (
    <div className="container mx-auto py-8">
      <Breadcrumb />
      <ModuleHeader module={module} progress={progress} />
      
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 mt-8">
        <div className="lg:col-span-2">
          <TheoryContent content={module.theory_content} />
        </div>
        <div>
          <ChallengesList challenges={challenges} />
        </div>
      </div>
    </div>
  );
}
```

#### Challenge Detail Page
```typescript
// frontend/app/challenges/[slug]/page.tsx
export default async function ChallengePage({ params }: { params: { slug: string } }) {
  const challenge = await getChallenge(params.slug);
  const instance = await getActiveInstance(challenge.id);
  
  return (
    <div className="container mx-auto py-8">
      <ChallengeHeader challenge={challenge} />
      
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mt-8">
        <div>
          <ChallengeDescription description={challenge.description} />
          <HintSection hints={challenge.hints} />
        </div>
        <div>
          <InstanceControls instance={instance} challenge={challenge} />
          <FlagSubmission challengeId={challenge.id} />
        </div>
      </div>
    </div>
  );
}
```

### 4. Progress Tracking Service

```go
// backend/internal/services/progress.go
func (s *ProgressService) StartModule(userID, moduleID string) (*UserModuleProgress, error) {
    progress := &UserModuleProgress{
        UserID:   userID,
        ModuleID: moduleID,
        Status:   "in_progress",
        StartedAt: time.Now(),
    }
    
    return s.repo.Create(progress)
}

func (s *ProgressService) UpdateProgress(userID, moduleID string) error {
    // Calculate progress based on completed challenges
    challenges := s.challengeRepo.GetByModule(moduleID)
    solved := s.attemptRepo.GetSolvedCount(userID, moduleID)
    
    progress := float64(solved) / float64(len(challenges)) * 100
    
    if progress == 100 {
        // Mark module as completed
    }
}
```

### 5. Content Management

#### Markdown Renderer
```typescript
// frontend/components/markdown-renderer.tsx
import { ReactMarkdown } from 'react-markdown';
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';
import { vscDarkPlus } from 'react-syntax-highlighter/dist/esm/styles/prism';

export function MarkdownRenderer({ content }: { content: string }) {
  return (
    <ReactMarkdown
      components={{
        code({ node, inline, className, children, ...props }) {
          const match = /language-(\w+)/.exec(className || '');
          return !inline && match ? (
            <SyntaxHighlighter
              style={vscDarkPlus}
              language={match[1]}
              PreTag="div"
            >
              {String(children).replace(/\n$/, '')}
            </SyntaxHighlighter>
          ) : (
            <code className={className} {...props}>
              {children}
            </code>
          );
        },
      }}
    >
      {content}
    </ReactMarkdown>
  );
}
```

### 6. Admin CMS (Basic)

#### Module Editor
```typescript
// frontend/app/admin/modules/new/page.tsx
export default function NewModulePage() {
  const form = useForm<ModuleFormData>();
  
  return (
    <form onSubmit={form.handleSubmit(onSubmit)}>
      <Input label="Title" {...form.register('title')} />
      <Textarea label="Description" {...form.register('description')} />
      <Select label="Category" {...form.register('category_id')} />
      <Select label="Difficulty" {...form.register('difficulty')} />
      <MarkdownEditor label="Theory Content" {...form.register('theory_content')} />
      <Button type="submit">Create Module</Button>
    </form>
  );
}
```

## Deliverables
- [ ] Categories system (CRUD)
- [ ] Modules system (CRUD)
- [ ] Challenges system (CRUD)
- [ ] User progress tracking
- [ ] Module detail pages
- [ ] Challenge detail pages
- [ ] Learning paths navigation
- [ ] Markdown content renderer
- [ ] Basic admin CMS
- [ ] Progress calculation logic
- [ ] Prerequisites system

## Testing Checklist
- [ ] Create category
- [ ] Create module
- [ ] Create challenge
- [ ] Start module (creates progress)
- [ ] View module with progress
- [ ] Submit flag (validation)
- [ ] Progress updates correctly
- [ ] Prerequisites enforced

## Next Phase
→ **Phase 3: Lab Environment System**

