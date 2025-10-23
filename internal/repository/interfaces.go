package repository

import (
	"context"
	"mini-pos/internal/domain"

	"gorm.io/gorm"
)

type Tx interface {
	Begin() *gorm.DB
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id uint) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	Delete(ctx context.Context, id uint) error
}

type MaterialRepository interface {
	Create(ctx context.Context, material *domain.Material) error
	GetByID(ctx context.Context, id uint) (*domain.Material, error)
	GetAll(ctx context.Context) ([]domain.Material, error)
	UpdateStock(ctx context.Context, id uint, stock float64) error
	Delete(ctx context.Context, id uint) error
}

type MenuRepository interface {
	Create(ctx context.Context, menu *domain.Menu) error
	GetByID(ctx context.Context, id uint) (*domain.Menu, error)
	GetAllPaginated(ctx context.Context, page, pageSize int) ([]domain.Menu, int64, error)
	Update(ctx context.Context, menu *domain.Menu) error
	Delete(ctx context.Context, id uint) error
}

type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	CreateOrderItems(ctx context.Context, items []domain.OrderItem) error
	GetAll(ctx context.Context, userID uint, status *string, page, pageSize int) ([]domain.Order, int64, error)
}

type BOMRepository interface {
	SetBOMForMenu(ctx context.Context, menuID uint, boms []domain.BOM) error
	GetByMenuID(ctx context.Context, menuID uint) ([]domain.BOM, error)
}
