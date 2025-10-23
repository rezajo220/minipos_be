package usecase

import (
	"context"
	"errors"
	"fmt"
	"mini-pos/internal/domain"
	"mini-pos/internal/repository"
	"mini-pos/internal/repository/postgres"

	"gorm.io/gorm"
)

type OrderUsecase struct {
	db           *gorm.DB
	orderRepo    repository.OrderRepository
	menuRepo     repository.MenuRepository
	materialRepo repository.MaterialRepository
}

func NewOrderUsecase(
	db *gorm.DB,
	orderRepo repository.OrderRepository,
	menuRepo repository.MenuRepository,
	materialRepo repository.MaterialRepository,
) *OrderUsecase {
	if db == nil {
		panic("db cannot be nil")
	}
	return &OrderUsecase{
		db:           db,
		orderRepo:    orderRepo,
		menuRepo:     menuRepo,
		materialRepo: materialRepo,
	}
}

func (u *OrderUsecase) CreateOrder(ctx context.Context, userID uint, items []domain.OrderItem) error {
	if len(items) == 0 {
		return errors.New("order must contain at least one item")
	}

	return u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		orderRepoTx := postgres.NewOrderRepository(tx)
		menuRepoTx := postgres.NewMenuRepository(tx)
		materialRepoTx := postgres.NewMaterialRepository(tx)

		for _, item := range items {
			if item.Quantity <= 0 {
				return errors.New("item quantity must be positive")
			}

			menu, err := menuRepoTx.GetByID(ctx, item.MenuID)
			if err != nil {
				return fmt.Errorf("failed to get menu %d: %w", item.MenuID, err)
			}
			if menu == nil {
				return fmt.Errorf("menu %d not found", item.MenuID)
			}

			for _, bom := range menu.BOM {
				required := bom.Quantity * float64(item.Quantity)
				if bom.Material.Stock < required {
					return fmt.Errorf("insufficient stock for material '%s': have %.2f, need %.2f",
						bom.Material.Name, bom.Material.Stock, required)
				}
			}
		}

		order := &domain.Order{
			UserID: userID,
			Status: "pending",
		}
		if err := orderRepoTx.Create(ctx, order); err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}

		for i := range items {
			items[i].OrderID = order.ID
		}
		if err := orderRepoTx.CreateOrderItems(ctx, items); err != nil {
			return fmt.Errorf("failed to create order items: %w", err)
		}
		for _, item := range items {
			menu, _ := menuRepoTx.GetByID(ctx, item.MenuID)
			for _, bom := range menu.BOM {
				newStock := bom.Material.Stock - (bom.Quantity * float64(item.Quantity))
				if err := materialRepoTx.UpdateStock(ctx, bom.MaterialID, newStock); err != nil {
					return fmt.Errorf("failed to update stock for material %d: %w", bom.MaterialID, err)
				}
			}
		}

		return nil
	})
}

func (u *OrderUsecase) GetAllOrders(
	ctx context.Context,
	currentUserID uint,
	role domain.Role,
	status *string,
	page, pageSize int,
) ([]domain.Order, int64, error) {
	var userID uint
	if role == domain.RoleCustomer {
		userID = currentUserID
	}

	return u.orderRepo.GetAll(ctx, userID, status, page, pageSize)
}
