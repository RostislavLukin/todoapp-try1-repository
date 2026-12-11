package usersservice

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
)

func (u *UsersService) PatchUser(
	ctx context.Context,
	userID int,
	user domain.User,
) (domain.User, error) {
	patchedUser, err := u.repository.PatchUser(ctx, userID, user)
	if err != nil {
		return domain.User{}, fmt.Errorf(
			"repository patch user: %w",
			err,
		)
	}
	fmt.Println("from service: ", user)
	return patchedUser, nil
}
