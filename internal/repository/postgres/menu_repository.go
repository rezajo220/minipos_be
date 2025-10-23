package postgres

import (
	"context"
	"errors"
	"fmt"
	"mini-pos/internal/domain"
	"mini-pos/internal/repository"

	"gorm.io/gorm"
)

var _ repository.MenuRepository = (*MenuRepository)(nil)

type MenuRepository struct {
	db *gorm.DB
}

func NewMenuRepository(db *gorm.DB) *MenuRepository {
	return &MenuRepository{db: db}
}

func (r *MenuRepository) Create(ctx context.Context, m *domain.Menu) error {
	err := r.db.WithContext(ctx).Create(m).Error
	if err != nil {
		return fmt.Errorf("failed to create menu: %w", err)
	}
	return nil
}

func (r *MenuRepository) GetByID(ctx context.Context, id uint) (*domain.Menu, error) {
	var m domain.Menu
	err := r.db.WithContext(ctx).Preload("BOM.Material").Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get menu: %w", err)
	}
	return &m, nil
}

func (r *MenuRepository) GetAllPaginated(ctx context.Context, page, pageSize int) ([]domain.Menu, int64, error) {
	var menus []domain.Menu
	var total int64

	offset := (page - 1) * pageSize
	db := r.db.WithContext(ctx)

	err := db.Model(&domain.Menu{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count menus: %w", err)
	}

	err = db.Offset(offset).Limit(pageSize).Preload("BOM.Material").Find(&menus).Error
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch menus: %w", err)
	}

	return menus, total, nil
}

func (r *MenuRepository) Update(ctx context.Context, menu *domain.Menu) error {
	err := r.db.WithContext(ctx).Save(menu).Error
	if err != nil {
		return fmt.Errorf("failed to update menu: %w", err)
	}
	return nil
}

func (r *MenuRepository) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&domain.Menu{}, id).Error
	if err != nil {
		return fmt.Errorf("failed to delete menu: %w", err)
	}
	return nil
}
