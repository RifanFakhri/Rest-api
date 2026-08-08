package user

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	users := router.Group("/users")
	if authMiddleware != nil {
		users.Use(authMiddleware)
	}

	users.Post("/", handler.Create)
	users.Get("/", handler.GetAll)
	users.Get("/:id", handler.GetByID)
	users.Put("/:id", handler.Update)
	users.Delete("/:id", handler.Delete)
}
