package usecase

import (
	"context"
	"fmt"
	"mini-pos/internal/domain"
	"mini-pos/internal/repository"
)

type MenuUsecase struct {
	menuRepo repository.MenuRepository
	bomRepo  repository.BOMRepository
}

func NewMenuUsecase(menuRepo repository.MenuRepository, bomRepo repository.BOMRepository) *MenuUsecase {
	return &MenuUsecase{menuRepo: menuRepo, bomRepo: bomRepo}
}

func (u *MenuUsecase) Create(ctx context.Context, menu *domain.Menu) error {
	if err := u.menuRepo.Create(ctx, menu); err != nil {
		return fmt.Errorf("failed to create menu: %w", err)
	}
	return nil
}

func (u *MenuUsecase) GetByID(ctx context.Context, id uint) (*domain.Menu, error) {
	menu, err := u.menuRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get menu: %w", err)
	}
	if menu == nil {
		return nil, nil
	}
	return menu, nil
}

func (u *MenuUsecase) GetAllPaginated(ctx context.Context, page, pageSize int) ([]domain.Menu, int64, error) {
	menus, total, err := u.menuRepo.GetAllPaginated(ctx, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get menus: %w", err)
	}
	return menus, total, nil
}

func (u *MenuUsecase) Update(ctx context.Context, menu *domain.Menu) error {
	if err := u.menuRepo.Update(ctx, menu); err != nil {
		return fmt.Errorf("failed to update menu: %w", err)
	}
	return nil
}

func (u *MenuUsecase) Delete(ctx context.Context, id uint) error {
	if err := u.menuRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete menu: %w", err)
	}
	return nil
}

func (u *MenuUsecase) SetBOM(ctx context.Context, menuID uint, boms []domain.BOM) error {
	if err := u.bomRepo.SetBOMForMenu(ctx, menuID, boms); err != nil {
		return fmt.Errorf("failed to set BOM: %w", err)
	}
	return nil
}

func (u *MenuUsecase) GetMenuWithBOM(ctx context.Context, id uint) (*domain.Menu, error) {
	menu, err := u.menuRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get menu: %w", err)
	}
	if menu == nil {
		return nil, nil
	}
	// BOM is preloaded in GetByID via GORM Preload
	return menu, nil
}
