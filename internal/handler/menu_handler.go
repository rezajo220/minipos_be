package handler

import (
	"mini-pos/internal/domain"
	"mini-pos/internal/usecase"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type MenuHandler struct {
	usecase *usecase.MenuUsecase
}

func NewMenuHandler(u *usecase.MenuUsecase) *MenuHandler {
	return &MenuHandler{usecase: u}
}

type UpdateMenuReq struct {
	Name        string  `json:"name" validate:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" validate:"required,gt=0"`
}

type CreateMenuReq struct {
	Name        string    `json:"name" validate:"required"`
	Description string    `json:"description"`
	Price       float64   `json:"price" validate:"required,gt=0"`
	BOM         []BOMItem `json:"bom" validate:"required,dive"`
}

type BOMItem struct {
	MaterialID uint    `json:"material_id" validate:"required"`
	Quantity   float64 `json:"quantity" validate:"required,gt=0"`
}

type SetBOMReq struct {
	BOM []BOMItem `json:"bom" validate:"required,dive"`
}

func (h *MenuHandler) Create(c *fiber.Ctx) error {
	req := new(CreateMenuReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "validation failed"})
	}

	menu := &domain.Menu{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
	}

	if err := h.usecase.Create(c.Context(), menu); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create menu"})
	}
	return c.Status(201).JSON(menu)
}

func (h *MenuHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	size, _ := strconv.Atoi(c.Query("page_size", "10"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}

	menus, total, err := h.usecase.GetAllPaginated(c.Context(), page, size)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to fetch menus"})
	}

	return c.JSON(fiber.Map{
		"data": menus,
		"meta": fiber.Map{
			"page":        page,
			"page_size":   size,
			"total":       total,
			"total_pages": (total + int64(size) - 1) / int64(size),
		},
	})
}

func (h *MenuHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid ID"})
	}
	menu, err := h.usecase.GetByID(c.Context(), uint(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to get menu"})
	}
	if menu == nil {
		return c.Status(404).JSON(fiber.Map{"error": "menu not found"})
	}
	return c.JSON(menu)
}

func (h *MenuHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid ID"})
	}

	req := new(UpdateMenuReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "validation failed"})
	}

	menu := &domain.Menu{
		ID:          uint(id),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
	}

	if err := h.usecase.Update(c.Context(), menu); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to update menu"})
	}
	return c.JSON(menu)
}

func (h *MenuHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid ID"})
	}
	if err := h.usecase.Delete(c.Context(), uint(id)); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to delete menu"})
	}
	return c.JSON(fiber.Map{"message": "menu deleted"})
}

func (h *MenuHandler) SetBOM(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid ID"})
	}

	req := new(SetBOMReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "validation failed"})
	}

	boms := make([]domain.BOM, len(req.BOM))
	for i, item := range req.BOM {
		boms[i] = domain.BOM{
			MaterialID: item.MaterialID,
			Quantity:   item.Quantity,
		}
	}

	if err := h.usecase.SetBOM(c.Context(), uint(id), boms); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to update BOM"})
	}
	return c.JSON(fiber.Map{"message": "BOM updated"})
}
