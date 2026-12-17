package taskspostgres

import (
	"context"
	"fmt"
	errorsgo "todoapp-try1/internal/core/errors.go"
)

func (r *TasksRepository) DeleteTask(
	ctx context.Context,
	taskID int,
) error {
	ctx, cancel := context.WithTimeout(
		ctx,
		r.pool.OpTimeout(),
	)

	defer cancel()

	query := `
	DELETE FROM todoapp.tasks
	WHERE id=$1;
	`

	cmdTag, err := r.pool.Exec(ctx, query, taskID)

	if err != nil {
		return fmt.Errorf(
			"exec query: %w",
			err,
		)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"task with id='%d': %w",
			taskID,
			errorsgo.ErrNotFound,
		)
	}

	return nil
}
