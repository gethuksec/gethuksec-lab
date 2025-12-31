package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Email         string         `gorm:"uniqueIndex;not null" json:"email"`
	Username      string         `gorm:"uniqueIndex;not null" json:"username"`
	PasswordHash  string         `gorm:"not null" json:"-"`
	Role          string         `gorm:"default:user" json:"role"`
	Tier          string         `gorm:"default:free" json:"tier"`
	Points        int            `gorm:"default:0" json:"points"`
	Rank          int            `gorm:"default:0" json:"rank"`
	StreakCount   int            `gorm:"default:0" json:"streak_count"`
	LastActivityAt *time.Time    `json:"last_activity_at"`
	EmailVerified bool           `gorm:"default:false" json:"email_verified"`
	AvatarURL     *string        `json:"avatar_url"`
	Bio           *string        `json:"bio"`
	GithubURL     *string        `json:"github_url"`
	TwitterURL    *string        `json:"twitter_url"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

type Session struct {
	ID            uuid.UUID  `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	UserID        uuid.UUID  `gorm:"not null;index" json:"user_id"`
	Token         string     `gorm:"uniqueIndex;not null" json:"token"`
	IPAddress     *string    `gorm:"type:inet" json:"ip_address"`
	UserAgent     *string    `json:"user_agent"`
	ExpiresAt     time.Time  `gorm:"not null;index" json:"expires_at"`
	CreatedAt     time.Time  `json:"created_at"`
	LastActivityAt time.Time `json:"last_activity_at"`
	User          User       `gorm:"foreignKey:UserID" json:"-"`
}

