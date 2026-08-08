package role

import (
	"strconv"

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

func (h *Handler) Create(c *fiber.Ctx) error {
	var req CreateRoleDTO
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body", err.Error())
	}

	if errs := h.validator.Validate(req); len(errs) > 0 {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validation failed", errs)
	}

	res, err := h.service.CreateRole(req)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
	}

	return response.Success(c, fiber.StatusCreated, "Role created successfully", res)
}

func (h *Handler) GetAll(c *fiber.Ctx) error {
	roles, err := h.service.GetRoles()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Failed to retrieve roles", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Roles retrieved successfully", roles)
}

func (h *Handler) GetByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid role ID", nil)
	}

	role, err := h.service.GetRoleByID(uint(id))
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
	}

	return response.Success(c, fiber.StatusOK, "Role retrieved successfully", role)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid role ID", nil)
	}

	var req UpdateRoleDTO
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid request body", err.Error())
	}

	if errs := h.validator.Validate(req); len(errs) > 0 {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validation failed", errs)
	}

	res, err := h.service.UpdateRole(uint(id), req)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
	}

	return response.Success(c, fiber.StatusOK, "Role updated successfully", res)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid role ID", nil)
	}

	if err := h.service.DeleteRole(uint(id)); err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
	}

	return response.Success(c, fiber.StatusOK, "Role deleted successfully", nil)
}
