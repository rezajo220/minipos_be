package postgres

import (
	"context"
	"fmt"
	"mini-pos/internal/domain"
	"mini-pos/internal/repository"

	"gorm.io/gorm"
)

var _ repository.BOMRepository = (*BOMRepository)(nil)

type BOMRepository struct {
	db *gorm.DB
}

func NewBOMRepository(db *gorm.DB) *BOMRepository {
	return &BOMRepository{db: db}
}

func (r *BOMRepository) GetByMenuID(ctx context.Context, menuID uint) ([]domain.BOM, error) {
	var boms []domain.BOM
	err := r.db.WithContext(ctx).
		Where("menu_id = ?", menuID).
		Preload("Material").
		Find(&boms).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get BOM: %w", err)
	}
	return boms, nil
}

func (r *BOMRepository) SetBOMForMenu(ctx context.Context, menuID uint, boms []domain.BOM) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	// Delete existing BOM
	if err := tx.Where("menu_id = ?", menuID).Delete(&domain.BOM{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete old BOM: %w", err)
	}

	// Insert new BOM
	if len(boms) > 0 {
		for i := range boms {
			boms[i].MenuID = menuID
		}
		if err := tx.CreateInBatches(boms, 100).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to create new BOM: %w", err)
		}
	}

	return tx.Commit().Error
}
