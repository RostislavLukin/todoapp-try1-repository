package userspostgres

import repositorypostgres "todoapp-try1/internal/core/repository/postgres"

type UsersRepository struct {
	pool repositorypostgres.Pool
}

func NewUsersRepository(
	pool repositorypostgres.Pool,
) *UsersRepository {
	return &UsersRepository{
		pool: pool,
	}
}
