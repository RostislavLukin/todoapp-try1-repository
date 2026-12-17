package taskspostgres

import (
	"context"
	"errors"
	"fmt"
	"todoapp-try1/internal/core/domain"
	errorsgo "todoapp-try1/internal/core/errors.go"
	repositorypostgres "todoapp-try1/internal/core/repository/postgres"
)

func (r *TasksRepository) PatchTask(
	ctx context.Context,
	taskID int,
	task domain.Task,
) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		r.pool.OpTimeout(),
	)

	defer cancel()

	query := `
	UPDATE todoapp.tasks
	SET 	
		title=$1,
		description=$2, 
		completed=$3, 
		completed_at=$4,
		version=version+1
	WHERE id=$5 AND version=$6

	RETURNING
		id,
		version,
		title,
		description,
		completed,
		created_at,
		completed_at,
		author_user_id;
		`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Completed,
		task.Completed_at,
		taskID,
		task.Version,
	)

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
				"task with id='%d' concurently accessed: %w",
				taskID,
				errorsgo.ErrConflict,
			)
		}
		return domain.Task{}, fmt.Errorf(
			"scan error: %w",
			err,
		)
	}

	taskDomain := taskDomainFromModel(taskModel)

	return taskDomain, nil
}
