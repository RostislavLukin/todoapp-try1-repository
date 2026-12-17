package usersservice

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
	errorsgo "todoapp-try1/internal/core/errors.go"
)

func (s *UsersService) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]domain.User, error) {
	if limit != nil && *limit < 0 {
		return nil, fmt.Errorf(
			"'limit' must be non-negative: %w",
			errorsgo.ErrInvalidArgument,
		)
	}

	if offset != nil && *offset < 0 {
		return nil, fmt.Errorf(
			"'offset' must be non negative: %w",
			errorsgo.ErrInvalidArgument,
		)
	}

	users, err := s.repository.GetUsers(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed get users from repository: %w", err)
	}

	return users, nil
}
