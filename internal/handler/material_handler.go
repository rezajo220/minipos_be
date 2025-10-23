package handler

import (
	"mini-pos/internal/domain"
	"mini-pos/internal/usecase"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type MaterialHandler struct {
	usecase *usecase.MaterialUsecase
}

func NewMaterialHandler(u *usecase.MaterialUsecase) *MaterialHandler {
	return &MaterialHandler{usecase: u}
}

type CreateMaterialReq struct {
	Name  string  `json:"name" validate:"required"`
	Stock float64 `json:"stock" validate:"required,gte=0"`
	Unit  string  `json:"unit" validate:"required"`
}

type UpdateMaterialReq struct {
	Name  string  `json:"name" validate:"required"`
	Stock float64 `json:"stock" validate:"required,gte=0"`
	Unit  string  `json:"unit" validate:"required"`
}

func (h *MaterialHandler) Create(c *fiber.Ctx) error {
	req := new(CreateMaterialReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "validation failed"})
	}

	mat := &domain.Material{
		Name:  req.Name,
		Stock: req.Stock,
		Unit:  req.Unit,
	}

	if err := h.usecase.Create(c.Context(), mat); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create material"})
	}
	return c.Status(201).JSON(mat)
}

func (h *MaterialHandler) GetAll(c *fiber.Ctx) error {
	materials, err := h.usecase.GetAll(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to fetch materials"})
	}
	return c.JSON(materials)
}

func (h *MaterialHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid ID"})
	}
	mat, err := h.usecase.GetByID(c.Context(), uint(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to get material"})
	}
	if mat == nil {
		return c.Status(404).JSON(fiber.Map{"error": "material not found"})
	}
	return c.JSON(mat)
}

func (h *MaterialHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid ID"})
	}

	req := new(UpdateMaterialReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "validation failed"})
	}

	mat := &domain.Material{
		ID:    uint(id),
		Name:  req.Name,
		Stock: req.Stock,
		Unit:  req.Unit,
	}

	if err := h.usecase.UpdateStock(c.Context(), uint(id), req.Stock); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to update material"})
	}
	// Or use a full Update method if you have one
	return c.JSON(mat)
}

func (h *MaterialHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid ID"})
	}
	if err := h.usecase.Delete(c.Context(), uint(id)); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to delete material"})
	}
	return c.JSON(fiber.Map{"message": "material deleted"})
}
