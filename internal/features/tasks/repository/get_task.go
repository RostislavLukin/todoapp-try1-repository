package taskspostgres

import (
	"context"
	"errors"
	"fmt"
	"todoapp-try1/internal/core/domain"
	errorsgo "todoapp-try1/internal/core/errors.go"
	repositorypostgres "todoapp-try1/internal/core/repository/postgres"
)

func (r *TasksRepository) GetTask(
	ctx context.Context,
	taskID int,
) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		r.pool.OpTimeout(),
	)

	defer cancel()

	query := `
	SELECT id, version, title, description, completed, created_at, completed_at, author_user_id
	FROM todoapp.tasks
	WHERE id=$1;
	`

	row := r.pool.QueryRow(ctx, query, taskID)

	var taskModel TaskModel

	err := row.Scan(
		&taskModel.ID,
		&taskModel.Version,
		&taskModel.Title,
		&taskModel.Description,
		&taskModel.Completed,
		&taskModel.Created_at,
		&taskModel.Completed_at,
		&taskModel.AuthorUserID,
	)

	if err != nil {
		if errors.Is(err, repositorypostgres.ErrNoRows) {
			return domain.Task{}, fmt.Errorf(
				"user by id='%d': %w",
				taskID,
				errorsgo.ErrNotFound,
			)
		}
	}

	taskDomain := taskDomainFromModel(taskModel)

	return taskDomain, nil
}
