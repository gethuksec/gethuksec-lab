package handlers

import (
	"time"

	"github.com/gethuksec/platform/internal/auth"
	"github.com/gethuksec/platform/internal/config"
	"github.com/gethuksec/platform/internal/models"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Username string `json:"username" validate:"required,min=3,max=50"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Check if user exists (exclude soft-deleted)
	var existingUser models.User
	result := config.DB.Where("(email = ? OR username = ?) AND deleted_at IS NULL", req.Email, req.Username).First(&existingUser)
	if result.Error == nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Email or username already exists",
		})
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to hash password",
		})
	}

	// Create user
	user := models.User{
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: hashedPassword,
		Role:         "user",
		Tier:         "free",
	}

	if err := config.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create user",
		})
	}

	// Generate token
	token, err := auth.GenerateToken(user.ID, user.Role, user.Tier)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to generate token",
		})
	}

	// Create session
	session := models.Session{
		UserID:        user.ID,
		Token:         token,
		IPAddress:     getIPAddress(c),
		UserAgent:     getStringPtr(c.Get("User-Agent")),
		ExpiresAt:     time.Now().Add(30 * 24 * time.Hour),
		LastActivityAt: time.Now(),
	}
	if err := config.DB.Create(&session).Error; err != nil {
		// Log error but don't fail registration
		// Session can be created later in middleware if needed
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"user": fiber.Map{
			"id":       user.ID,
			"email":    user.Email,
			"username": user.Username,
			"role":     user.Role,
			"tier":     user.Tier,
		},
		"token": token,
	})
}

func Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Find user (exclude soft-deleted)
	var user models.User
	if err := config.DB.Where("email = ? AND deleted_at IS NULL", req.Email).First(&user).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "Invalid email or password",
		})
	}

	// Verify password
	valid, err := auth.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Password verification error",
		})
	}
	if !valid {
		return c.Status(401).JSON(fiber.Map{
			"error": "Invalid email or password",
		})
	}

	// Generate token
	token, err := auth.GenerateToken(user.ID, user.Role, user.Tier)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to generate token",
		})
	}

	// Create session
	session := models.Session{
		UserID:        user.ID,
		Token:         token,
		IPAddress:     getIPAddress(c),
		UserAgent:     getStringPtr(c.Get("User-Agent")),
		ExpiresAt:     time.Now().Add(30 * 24 * time.Hour),
		LastActivityAt: time.Now(),
	}
	if err := config.DB.Create(&session).Error; err != nil {
		// Log error but don't fail login
		// Session can be created later in middleware if needed
	}

	// Update last activity
	now := time.Now()
	user.LastActivityAt = &now
	config.DB.Save(&user)

	return c.JSON(fiber.Map{
		"success": true,
		"user": fiber.Map{
			"id":       user.ID,
			"email":    user.Email,
			"username": user.Username,
			"role":     user.Role,
			"tier":     user.Tier,
			"points":   user.Points,
		},
		"token": token,
	})
}

func Logout(c *fiber.Ctx) error {
	token := c.Get("Authorization")
	if token != "" && len(token) > 7 {
		token = token[7:] // Remove "Bearer " prefix
		config.DB.Where("token = ?", token).Delete(&models.Session{})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Logged out successfully",
	})
}

func GetMe(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	var user models.User
	if err := config.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	return c.JSON(fiber.Map{
		"id":            user.ID,
		"email":         user.Email,
		"username":      user.Username,
		"role":          user.Role,
		"tier":          user.Tier,
		"points":        user.Points,
		"rank":          user.Rank,
		"streak_count":  user.StreakCount,
		"email_verified": user.EmailVerified,
		"avatar_url":    user.AvatarURL,
		"bio":           user.Bio,
		"created_at":    user.CreatedAt,
	})
}

// Helper functions
func getIPAddress(c *fiber.Ctx) *string {
	ip := c.IP()
	return &ip
}

func getStringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

