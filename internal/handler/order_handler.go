package handler

import (
	"mini-pos/internal/domain"
	"mini-pos/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type OrderHandler struct {
	usecase *usecase.OrderUsecase
}

func NewOrderHandler(u *usecase.OrderUsecase) *OrderHandler {
	return &OrderHandler{usecase: u}
}

type CreateOrderReq struct {
	Items []OrderItemReq `json:"items" validate:"required,min=1,dive"`
}

type OrderItemReq struct {
	MenuID   uint `json:"menu_id" validate:"required"`
	Quantity int  `json:"quantity" validate:"required,min=1"`
}

func (h *OrderHandler) Create(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	req := new(CreateOrderReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "validation failed"})
	}

	items := make([]domain.OrderItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = domain.OrderItem{
			MenuID:   item.MenuID,
			Quantity: item.Quantity,
		}
	}

	if err := h.usecase.CreateOrder(c.Context(), userID, items); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "order created successfully"})
}

type GetOrdersReq struct {
	Status   *string `query:"status"`
	Page     int     `query:"page"`
	PageSize int     `query:"page_size"`
}

func (h *OrderHandler) GetOrders(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	role := c.Locals("role").(domain.Role)

	// Parse query params
	var req GetOrdersReq
	if err := c.QueryParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid query params"})
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	orders, total, err := h.usecase.GetAllOrders(
		c.Context(),
		userID,
		role,
		req.Status,
		req.Page,
		req.PageSize,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to fetch orders"})
	}

	return c.JSON(fiber.Map{
		"data": orders,
		"meta": fiber.Map{
			"page":        req.Page,
			"page_size":   req.PageSize,
			"total":       total,
			"total_pages": (total + int64(req.PageSize) - 1) / int64(req.PageSize),
		},
	})
}
