package userspostgres

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
)

func (r *UsersRepository) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]domain.User, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		r.pool.OpTimeout(),
	)

	defer cancel()

	query := `
	SELECT full_name, phone_number, id, version
	FROM todoapp.users
	ORDER BY id ASC
	LIMIT $1
	OFFSET $2;
	`
	fmt.Printf("query: %q\nargs: limit=%v offset=%v\n", query, limit, offset)
	rows, err := r.pool.Query(ctx, query, limit, offset)

	if err != nil {
		return nil, fmt.Errorf("select users: %w", err)
	}

	defer rows.Close()

	var models []UserModel

	for rows.Next() {

		var userModel UserModel

		err := rows.Scan(
			&userModel.FullName,
			&userModel.PhoneNumber,
			&userModel.ID,
			&userModel.Version,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"scan error: %w", err,
			)
		}

		models = append(models, userModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("next rows: %w", err)
	}

	userDomains := userDomainsFromModels(models)

	return userDomains, nil
}
