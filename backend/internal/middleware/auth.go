package middleware

import (
	"time"

	"github.com/gethuksec/platform/internal/auth"
	"github.com/gethuksec/platform/internal/config"
	"github.com/gethuksec/platform/internal/models"
	"github.com/gofiber/fiber/v2"
)

func RequireAuth(c *fiber.Ctx) error {
	token := c.Get("Authorization")
	if token == "" {
		return c.Status(401).JSON(fiber.Map{
			"error": "Authorization header required",
		})
	}

	// Remove "Bearer " prefix if present
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	// Verify token
	claims, err := auth.VerifyToken(token)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "Invalid or expired token",
		})
	}

	// Check if session exists
	var session models.Session
	if err := config.DB.Where("token = ? AND expires_at > NOW()", token).First(&session).Error; err != nil {
		// If session not found but JWT is valid, verify user exists
		var user models.User
		if err := config.DB.Where("id = ? AND deleted_at IS NULL", claims.UserID).First(&user).Error; err != nil {
			return c.Status(401).JSON(fiber.Map{
				"error": "User not found",
			})
		}
		
		// Create new session if JWT is valid but session doesn't exist
		// This handles cases where session was deleted but JWT is still valid
		expiresAt := claims.ExpiresAt.Time
		if expiresAt.IsZero() {
			expiresAt = time.Now().Add(30 * 24 * time.Hour)
		}
		
		session = models.Session{
			UserID:        claims.UserID,
			Token:         token,
			IPAddress:     getStringPtr(c.IP()),
			UserAgent:     getStringPtr(c.Get("User-Agent")),
			ExpiresAt:     expiresAt,
			LastActivityAt: time.Now(),
		}
		if err := config.DB.Create(&session).Error; err != nil {
			// If session creation fails, still allow if JWT is valid
			// This is a fallback for cases where session table has issues
		}
	} else {
		// Update last activity
		session.LastActivityAt = time.Now()
		config.DB.Save(&session)
	}

	// Set user info in context
	c.Locals("userID", claims.UserID)
	c.Locals("role", claims.Role)
	c.Locals("tier", claims.Tier)

	return c.Next()
}

func getStringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole := c.Locals("role").(string)
		
		for _, role := range roles {
			if userRole == role {
				return c.Next()
			}
		}

		return c.Status(403).JSON(fiber.Map{
			"error": "Insufficient permissions",
		})
	}
}

func RequireTier(tiers ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userTier := c.Locals("tier").(string)
		
		for _, tier := range tiers {
			if userTier == tier {
				return c.Next()
			}
		}

		return c.Status(403).JSON(fiber.Map{
			"error": "This feature requires a higher tier",
		})
	}
}

