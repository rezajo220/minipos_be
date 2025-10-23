package handler

import (
	"mini-pos/internal/domain"
	"mini-pos/internal/usecase"
	"mini-pos/pkg/token"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	usecase *usecase.UserUsecase
}

func NewUserHandler(u *usecase.UserUsecase) *UserHandler {
	return &UserHandler{usecase: u}
}

type RegisterReq struct {
	Username string `json:"username" validate:"required,min=3"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type AddStaffReq struct {
	Username string      `json:"username" validate:"required,min=3"`
	Email    string      `json:"email" validate:"required,email"`
	Password string      `json:"password" validate:"required,min=6"`
	Role     domain.Role `json:"role" validate:"required,oneof=cashier admin"`
}

type LoginReq struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

func (h *UserHandler) Register(c *fiber.Ctx) error {
	req := new(RegisterReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "validation failed"})
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	user := &domain.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hash),
		Role:     domain.RoleCustomer,
	}

	if err := h.usecase.Register(c.Context(), user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"message": "customer registered"})
}

func (h *UserHandler) Login(c *fiber.Ctx) error {
	req := new(LoginReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "validation failed"})
	}

	user, err := h.usecase.Login(c.Context(), req.Username, req.Password)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	tokenStr, _ := token.GenerateToken(user.ID, user.Role)
	return c.JSON(fiber.Map{
		"token": tokenStr,
		"user":  fiber.Map{"id": user.ID, "username": user.Username, "role": user.Role},
	})
}

func (h *UserHandler) AddStaff(c *fiber.Ctx) error {
	req := new(AddStaffReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "validation failed"})
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	user := &domain.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hash),
		Role:     req.Role,
	}

	if err := h.usecase.Register(c.Context(), user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "staff added successfully"})
}
