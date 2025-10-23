package usecase

import (
	"context"
	"fmt"
	"mini-pos/internal/domain"
	"mini-pos/internal/repository"
)

type MaterialUsecase struct {
	repo repository.MaterialRepository
}

func NewMaterialUsecase(repo repository.MaterialRepository) *MaterialUsecase {
	return &MaterialUsecase{repo: repo}
}

func (u *MaterialUsecase) Create(ctx context.Context, material *domain.Material) error {
	if err := u.repo.Create(ctx, material); err != nil {
		return fmt.Errorf("failed to create material: %w", err)
	}
	return nil
}

func (u *MaterialUsecase) GetByID(ctx context.Context, id uint) (*domain.Material, error) {
	material, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get material: %w", err)
	}
	if material == nil {
		return nil, nil
	}
	return material, nil
}

func (u *MaterialUsecase) GetAll(ctx context.Context) ([]domain.Material, error) {
	materials, err := u.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get materials: %w", err)
	}
	return materials, nil
}

func (u *MaterialUsecase) UpdateStock(ctx context.Context, id uint, stock float64) error {
	if err := u.repo.UpdateStock(ctx, id, stock); err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}
	return nil
}

func (u *MaterialUsecase) Delete(ctx context.Context, id uint) error {
	if err := u.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete material: %w", err)
	}
	return nil
}
