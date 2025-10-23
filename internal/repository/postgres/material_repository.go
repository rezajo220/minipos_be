package postgres

import (
	"context"
	"errors"
	"fmt"
	"mini-pos/internal/domain"
	"mini-pos/internal/repository"

	"gorm.io/gorm"
)

var _ repository.MaterialRepository = (*MaterialRepository)(nil)

type MaterialRepository struct {
	db *gorm.DB
}

func NewMaterialRepository(db *gorm.DB) *MaterialRepository {
	return &MaterialRepository{db: db}
}

func (r *MaterialRepository) Create(ctx context.Context, m *domain.Material) error {
	err := r.db.WithContext(ctx).Create(m).Error
	if err != nil {
		return fmt.Errorf("failed to create material: %w", err)
	}
	return nil
}

func (r *MaterialRepository) GetByID(ctx context.Context, id uint) (*domain.Material, error) {
	var m domain.Material
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get material: %w", err)
	}
	return &m, nil
}

func (r *MaterialRepository) GetAll(ctx context.Context) ([]domain.Material, error) {
	var materials []domain.Material
	err := r.db.WithContext(ctx).Find(&materials).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get materials: %w", err)
	}
	return materials, nil
}

func (r *MaterialRepository) UpdateStock(ctx context.Context, id uint, stock float64) error {
	err := r.db.WithContext(ctx).Model(&domain.Material{}).
		Where("id = ?", id).
		Update("stock", stock).Error
	if err != nil {
		return fmt.Errorf("failed to update material stock: %w", err)
	}
	return nil
}

func (r *MaterialRepository) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&domain.Material{}, id).Error
	if err != nil {
		return fmt.Errorf("failed to delete material: %w", err)
	}
	return nil
}
