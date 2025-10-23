package middleware

import (
	"mini-pos/internal/domain"
	"mini-pos/pkg/token"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		auth := c.Get("Authorization")
		if len(auth) < 7 || auth[:7] != "Bearer " {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "missing or invalid token"})
		}
		tokenStr := auth[7:]
		claims, err := token.ValidateToken(tokenStr)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
		}
		c.Locals("userID", claims.UserID)
		c.Locals("role", claims.Role)
		return c.Next()
	}
}

func AdminOrCashierOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := c.Locals("role").(domain.Role)
		if role != domain.RoleAdmin && role != domain.RoleCashier {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "access denied"})
		}
		return c.Next()
	}
}
