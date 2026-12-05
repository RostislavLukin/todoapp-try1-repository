package usersservice

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
)

func (s *UsersService) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]domain.User, error) {
	users, err := s.repository.GetUsers(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed get users from repository: %w", err)
	}

	return users, nil
}
