package usersservice

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
)

func (h *UsersService) GetUser(
	ctx context.Context,
	userID int,
) (domain.User, error) {
	user, err := h.repository.GetUser(ctx, userID)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user repository: %w", err)
	}

	return user, nil
}
