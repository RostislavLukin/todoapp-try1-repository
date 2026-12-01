package userspostgres

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
)

type UserModel struct {
	FullName    string
	PhoneNumber *string
	Version     int
	ID          int
}

func (r *UsersRepository) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		r.pool.OpTimeout(),
	)

	defer cancel()

	query := `
	INSERT INTO todoapp.users (full_name, phone_number)
	VALUES($1,$2)
	RETURNING version, id, full_name, phone_number;
	`

	row := r.pool.QueryRow(ctx, query, user.FullName, user.PhoneNumber)

	var userModel UserModel

	if err := row.Scan(
		&userModel.Version,
		&userModel.ID,
		&userModel.FullName,
		&userModel.PhoneNumber,
	); err != nil {
		return domain.User{}, fmt.Errorf("scan row: %w", err)
	}

	return domain.NewUser(
		userModel.FullName,
		userModel.PhoneNumber,
		userModel.Version,
		userModel.ID,
	), nil
}
