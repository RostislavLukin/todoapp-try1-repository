package userspostgres

import (
	"context"
	"errors"
	"fmt"
	"todoapp-try1/internal/core/domain"
	errorsgo "todoapp-try1/internal/core/errors.go"
	repositorypostgres "todoapp-try1/internal/core/repository/postgres"
)

func (r *UsersRepository) PatchUser(
	ctx context.Context,
	userID int,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		r.pool.OpTimeout(),
	)

	defer cancel()

	query := `
	UPDATE todoapp.users
	SET
		full_name=$1,
		phone_number=$2,
		version=version+1
	WHERE id=$3 AND version=$4
	RETURNING
		id,
		version,
		full_name,
		phone_number;
	`
	row := r.pool.QueryRow(
		ctx,
		query,
		user.FullName,
		user.PhoneNumber,
		user.ID,
		user.Version,
	)

	var userModel UserModel

	if err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.PhoneNumber,
	); err != nil {
		if errors.Is(
			err, repositorypostgres.ErrNoRows,
		) {
			return domain.User{}, fmt.Errorf(
				"user with id='%d' concurently acessed: %w",
				userID,
				errorsgo.ErrConflict,
			)
		}
		return domain.User{}, fmt.Errorf(
			"scan row: %w",
			err,
		)
	}

	userDomain := userDomainFromModel(userModel)

	return userDomain, nil
}
