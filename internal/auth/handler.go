package auth

import (
	"go-fiber-api/pkg/response"
	pkgValidator "go-fiber-api/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service   Service
	validator *pkgValidator.CustomValidator
}

func NewHandler(service Service, validator *pkgValidator.CustomValidator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

func (h *Handler) Register(c *fiber.Ctx) error {
	var req RegisterDTO
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body", err.Error())
	}

	if errs := h.validator.Validate(req); len(errs) > 0 {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validation failed", errs)
	}

	res, err := h.service.Register(req)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
	}

	return response.Success(c, fiber.StatusCreated, "User registered successfully", res)
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req LoginDTO
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body", err.Error())
	}

	if errs := h.validator.Validate(req); len(errs) > 0 {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validation failed", errs)
	}

	res, err := h.service.Login(req)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, err.Error(), nil)
	}

	return response.Success(c, fiber.StatusOK, "Login successful", res)
}

func (h *Handler) Me(c *fiber.Ctx) error {
	userIDVal := c.Locals("user_id")
	userID, ok := userIDVal.(uint)
	if !ok {
		return response.Error(c, fiber.StatusUnauthorized, "Unauthorized", nil)
	}

	res, err := h.service.GetProfile(userID)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
	}

	return response.Success(c, fiber.StatusOK, "User profile retrieved successfully", res)
}
