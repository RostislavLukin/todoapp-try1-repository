package userspostgres

import (
	"context"
	"errors"
	"fmt"
	"todoapp-try1/internal/core/domain"
	errorsgo "todoapp-try1/internal/core/errors.go"
	repositorypostgres "todoapp-try1/internal/core/repository/postgres"
)

func (r *UsersRepository) GetUser(
	ctx context.Context,
	userID int,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		r.pool.OpTimeout(),
	)

	defer cancel()

	query := `
	SELECT id, version, full_name, phone_number
	FROM todoapp.users 
	WHERE id=$1;
	`

	row := r.pool.QueryRow(ctx, query, userID)

	userModel := UserModel{}

	err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.PhoneNumber,
	)

	if err != nil {
		if errors.Is(err, repositorypostgres.ErrNoRows) {
			return domain.User{}, fmt.Errorf(
				"user with id=%d: %w",
				userID,
				errorsgo.ErrNotFound,
			)
		}
	}

	user := domain.NewUser(
		userModel.FullName,
		userModel.PhoneNumber,
		userModel.Version,
		userModel.ID,
	)

	return user, nil
}
