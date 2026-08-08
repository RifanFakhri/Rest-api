package role

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	roles := router.Group("/roles")
	if authMiddleware != nil {
		roles.Use(authMiddleware)
	}

	roles.Post("/", handler.Create)
	roles.Get("/", handler.GetAll)
	roles.Get("/:id", handler.GetByID)
	roles.Put("/:id", handler.Update)
	roles.Delete("/:id", handler.Delete)
}
