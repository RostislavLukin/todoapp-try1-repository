package statistics_postgres_repository

import repositorypostgres "todoapp-try1/internal/core/repository/postgres"

type StatisticsRepository struct {
	pool repositorypostgres.Pool
}

func NewStatisticsRepository(
	pool repositorypostgres.Pool,
) *StatisticsRepository {
	return &StatisticsRepository{
		pool: pool,
	}
}
