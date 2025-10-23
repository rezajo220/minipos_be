package usecase

import (
	"context"
	"errors"
	"mini-pos/internal/domain"
	"mini-pos/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(r repository.UserRepository) *UserUsecase {
	return &UserUsecase{repo: r}
}

func (u *UserUsecase) Register(ctx context.Context, user *domain.User) error {
	_, err := u.repo.GetByUsername(ctx, user.Username)
	if err == nil {
		return errors.New("username already exists")
	}
	_, err = u.repo.GetByUsername(ctx, user.Email)
	if err == nil {
		return errors.New("email already registered")
	}
	return u.repo.Create(ctx, user)
}

func (u *UserUsecase) Login(ctx context.Context, username, password string) (*domain.User, error) {
	user, err := u.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}
	return user, nil
}
