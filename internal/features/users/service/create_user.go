package usersservice

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
)

func (s *UsersService) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	if err := user.Validate(); err != nil {
		return domain.User{}, fmt.Errorf("validate user: %w", err)
	}

	createdUser, err := s.repository.CreateUser(ctx, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("repository create user: %w", err)
	}

	return createdUser, nil
}
