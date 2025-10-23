package postgres

import (
	"context"
	"fmt"
	"mini-pos/internal/domain"
	"mini-pos/internal/repository"

	"gorm.io/gorm"
)

var _ repository.OrderRepository = (*OrderRepository)(nil)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(ctx context.Context, order *domain.Order) error {
	err := r.db.WithContext(ctx).Create(order).Error
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}
	return nil
}

func (r *OrderRepository) CreateOrderItems(ctx context.Context, items []domain.OrderItem) error {
	if len(items) == 0 {
		return nil
	}
	err := r.db.WithContext(ctx).CreateInBatches(items, 100).Error
	if err != nil {
		return fmt.Errorf("failed to create order items: %w", err)
	}
	return nil
}

func (r *OrderRepository) GetAll(
	ctx context.Context,
	userID uint,
	status *string,
	page, pageSize int,
) ([]domain.Order, int64, error) {
	var orders []domain.Order
	var total int64

	offset := (page - 1) * pageSize
	db := r.db.WithContext(ctx).Model(&domain.Order{})

	if userID > 0 {
		db = db.Where("user_id = ?", userID)
	}

	if status != nil {
		db = db.Where("status = ?", *status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Offset(offset).
		Limit(pageSize).
		Preload("Items.Menu").
		Order("created_at DESC").
		Find(&orders).Error

	return orders, total, err
}
