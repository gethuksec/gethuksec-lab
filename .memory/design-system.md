# GethukSec Design System

Berdasarkan tema dari gethuksec.id dan themeExample, berikut adalah design system yang akan digunakan untuk platform training.

## Color Palette

### Primary Colors (Blue Theme)
```css
--primary-blue: #0066FF;        /* Main brand color */
--primary-blue-dark: #0052CC;   /* Darker variant */
--primary-blue-light: #3385FF;  /* Lighter variant */
--accent-cyan: #00D4FF;         /* Cyan accent */
--accent-purple: #6B5FFF;       /* Purple accent */
```

### Background Colors
```css
--bg-primary: #0A0E1A;          /* Deep dark blue/black */
--bg-secondary: #111827;        /* Card backgrounds */
--bg-tertiary: #1F2937;         /* Hover states */
--surface: rgba(17, 24, 39, 0.8);      /* Glass surface */
--surface-glass: rgba(17, 24, 39, 0.6); /* Transparent glass */
```

### Text Colors
```css
--text-primary: #F9FAFB;        /* Main text - almost white */
--text-secondary: #D1D5DB;      /* Secondary text */
--text-muted: #9CA3AF;          /* Disabled, placeholder */
```

### Gradients
```css
--gradient-primary: linear-gradient(135deg, #0066FF, #00D4FF);
--gradient-secondary: linear-gradient(135deg, #6B5FFF, #0066FF);
--gradient-mesh: 
  radial-gradient(circle at 20% 50%, rgba(0, 102, 255, 0.15) 0%, transparent 50%),
  radial-gradient(circle at 80% 80%, rgba(0, 212, 255, 0.1) 0%, transparent 50%),
  radial-gradient(circle at 40% 20%, rgba(107, 95, 255, 0.1) 0%, transparent 50%);
```

### Shadows & Glows
```css
--shadow-sm: 0 2px 8px rgba(0, 102, 255, 0.1);
--shadow-md: 0 4px 16px rgba(0, 102, 255, 0.15);
--shadow-lg: 0 8px 32px rgba(0, 102, 255, 0.2);
--shadow-glow: 0 0 30px rgba(0, 102, 255, 0.3);
```

## Typography

### Font Families
```css
--font-primary: 'Inter', sans-serif;        /* Body text */
--font-display: 'Space Grotesk', sans-serif; /* Headings */
--font-mono: 'JetBrains Mono', 'Fira Code', monospace; /* Code */
```

### Font Sizes
```css
--text-xs: 0.75rem;    /* 12px */
--text-sm: 0.875rem;   /* 14px */
--text-base: 1rem;     /* 16px */
--text-lg: 1.125rem;   /* 18px */
--text-xl: 1.25rem;    /* 20px */
--text-2xl: 1.5rem;    /* 24px */
--text-3xl: 1.875rem;  /* 30px */
--text-4xl: 2.25rem;   /* 36px */
--text-5xl: 3rem;      /* 48px */
```

## Spacing System
```css
--spacing-xs: 0.5rem;   /* 8px */
--spacing-sm: 1rem;      /* 16px */
--spacing-md: 1.5rem;    /* 24px */
--spacing-lg: 2rem;      /* 32px */
--spacing-xl: 3rem;      /* 48px */
--spacing-2xl: 4rem;     /* 64px */
```

## Border Radius
```css
--radius-sm: 8px;
--radius-md: 12px;
--radius-lg: 16px;
--radius-xl: 24px;
--radius-full: 9999px;
```

## Background Elements

### Grid Overlay
```css
.grid-overlay {
  background-image:
    linear-gradient(rgba(0, 102, 255, 0.03) 1px, transparent 1px),
    linear-gradient(90deg, rgba(0, 102, 255, 0.03) 1px, transparent 1px);
  background-size: 50px 50px;
}
```

### Gradient Mesh Background
```css
.bg-gradient {
  background: var(--gradient-mesh);
}
```

## Components

### Buttons

#### Primary Button
```css
.btn-primary {
  background: var(--gradient-primary);
  color: white;
  padding: 1rem 2rem;
  border-radius: var(--radius-md);
  font-weight: 600;
  box-shadow: var(--shadow-md);
  transition: all 0.3s ease;
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-lg);
}
```

#### Secondary Button
```css
.btn-secondary {
  background: var(--surface);
  color: var(--text-primary);
  border: 1px solid rgba(0, 102, 255, 0.3);
  backdrop-filter: blur(10px);
  padding: 1rem 2rem;
  border-radius: var(--radius-md);
}

.btn-secondary:hover {
  border-color: var(--primary-blue);
  background: rgba(0, 102, 255, 0.1);
}
```

### Cards

#### Glass Card
```css
.card {
  padding: var(--spacing-xl);
  background: var(--surface);
  border: 1px solid rgba(0, 102, 255, 0.1);
  border-radius: var(--radius-lg);
  backdrop-filter: blur(10px);
  transition: all 0.3s ease;
}

.card:hover {
  transform: translateY(-8px);
  border-color: var(--primary-blue);
  box-shadow: var(--shadow-glow);
  background: rgba(0, 102, 255, 0.05);
}
```

#### Module Card (HTB Style)
```css
.module-card {
  position: relative;
  overflow: hidden;
}

.module-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  width: 4px;
  height: 100%;
  background: var(--gradient-primary);
}
```

### Navigation

#### Navbar (Glassmorphism)
```css
.navbar {
  position: fixed;
  top: 0;
  width: 100%;
  padding: var(--spacing-md) 0;
  background: var(--surface-glass);
  backdrop-filter: blur(20px);
  border-bottom: 1px solid rgba(0, 102, 255, 0.1);
  z-index: 1000;
}
```

### Badges

#### Difficulty Badges
```css
.badge-easy {
  background: rgba(0, 212, 255, 0.1);
  color: #00D4FF;
  border: 1px solid rgba(0, 212, 255, 0.2);
  padding: 0.25rem 0.75rem;
  border-radius: var(--radius-sm);
  font-size: 0.875rem;
  font-weight: 600;
}

.badge-medium {
  background: rgba(0, 102, 255, 0.1);
  color: #0066FF;
  border: 1px solid rgba(0, 102, 255, 0.2);
}

.badge-hard {
  background: rgba(107, 95, 255, 0.1);
  color: #6B5FFF;
  border: 1px solid rgba(107, 95, 255, 0.2);
}
```

### Progress Bars

#### Terminal Style Progress
```css
.progress-bar {
  height: 4px;
  background: var(--bg-tertiary);
  border-radius: var(--radius-sm);
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: var(--gradient-primary);
  box-shadow: 0 0 10px rgba(0, 102, 255, 0.5);
  transition: width 0.3s ease;
}
```

### Terminal/Code Blocks

```css
.terminal {
  background: #0A0E1A;
  border: 1px solid rgba(0, 102, 255, 0.2);
  border-radius: var(--radius-lg);
  padding: var(--spacing-md);
  font-family: var(--font-mono);
  color: #00D4FF;
}

.code-block {
  background: var(--bg-secondary);
  border-left: 3px solid var(--primary-blue);
  padding: var(--spacing-md);
  font-family: var(--font-mono);
  font-size: var(--text-sm);
  line-height: 1.6;
  border-radius: var(--radius-md);
}
```

## Animations

### Fade In Up
```css
@keyframes fadeInUp {
  from {
    opacity: 0;
    transform: translateY(30px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
```

### Float Animation
```css
@keyframes float {
  0%, 100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-10px);
  }
}
```

### Wave Text
```css
@keyframes wave {
  0%, 100% {
    transform: translateY(0) rotate(0deg);
  }
  25% {
    transform: translateY(-15px) rotate(2deg);
  }
  50% {
    transform: translateY(0) rotate(0deg);
  }
  75% {
    transform: translateY(-10px) rotate(-2deg);
  }
}
```

### Gradient Shift
```css
@keyframes gradientShift {
  0%, 100% {
    background-position: 0% 50%;
  }
  50% {
    background-position: 100% 50%;
  }
}
```

## Special Effects

### Glow Text
```css
.gradient-text {
  background: var(--gradient-primary);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  display: inline-block;
  animation: gradientShift 3s ease infinite;
  background-size: 200% 200%;
}
```

### Floating Cards
```css
.floating-card {
  position: absolute;
  animation: floatCard 4s ease-in-out infinite;
}

@keyframes floatCard {
  0%, 100% {
    transform: translateY(0) rotate(0deg);
  }
  33% {
    transform: translateY(-20px) rotate(2deg);
  }
  66% {
    transform: translateY(10px) rotate(-2deg);
  }
}
```

## Responsive Breakpoints

```css
--mobile: 640px;
--tablet: 768px;
--desktop: 1024px;
--wide: 1280px;
```

## Key Design Principles

1. **Glassmorphism**: Use backdrop-filter blur untuk efek glass
2. **Gradient Accents**: Blue to cyan gradients untuk highlights
3. **Subtle Animations**: Smooth, tidak berlebihan
4. **Grid Overlay**: Subtle grid pattern di background
5. **Glow Effects**: Blue glow untuk interactive elements
6. **Dark First**: Always dark theme, no light mode
7. **Minimal Borders**: Thin borders dengan blue tint
8. **Floating Elements**: Cards dengan subtle float animation

## Implementation Notes

- Gunakan CSS variables untuk semua colors
- Implement glassmorphism dengan backdrop-filter
- Gunakan gradient untuk text highlights
- Subtle animations untuk micro-interactions
- Grid overlay untuk tech aesthetic
- Blue glow untuk hover states

