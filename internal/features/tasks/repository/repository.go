package taskspostgres

import repositorypostgres "todoapp-try1/internal/core/repository/postgres"

type TasksRepository struct {
	pool repositorypostgres.Pool
}

func NewTasksRepository(pool repositorypostgres.Pool) *TasksRepository {
	return &TasksRepository{
		pool: pool,
	}
}
