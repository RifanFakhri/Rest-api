package auth

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	auth := router.Group("/auth")

	auth.Post("/register", handler.Register)
	auth.Post("/login", handler.Login)

	if authMiddleware != nil {
		auth.Get("/me", authMiddleware, handler.Me)
	}
}
