package usersservice

import (
	"context"
	"todoapp-try1/internal/core/domain"
)

type UsersService struct {
	repository Repository
}

type Repository interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)

	DeleteUser(
		ctx context.Context,
		userID int,
	) error
}

func NewUsersService(repo Repository) *UsersService {
	return &UsersService{
		repository: repo,
	}
}
