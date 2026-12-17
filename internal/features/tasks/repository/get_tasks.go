package taskspostgres

import (
	"context"
	"fmt"
	"todoapp-try1/internal/core/domain"
)

func (r *TasksRepository) GetTasks(
	ctx context.Context,
	authorUserID *int,
	limit *int,
	offset *int,
) ([]domain.Task, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		r.pool.OpTimeout(),
	)

	defer cancel()

	query := `
	SELECT id, version, title, description, created_at, completed_at, completed, author_user_id
	FROM todoapp.tasks
	%s
	ORDER BY id ASC
	LIMIT $1
	OFFSET $2;
	`

	args := []any{limit, offset}

	if authorUserID != nil {
		query = fmt.Sprintf(
			query,
			"WHERE author_user_id=$3",
		)
		args = append(args, authorUserID)
	} else {
		query = fmt.Sprintf(
			query,
			"",
		)
	}

	rows, err := r.pool.Query(
		ctx,
		query,
		args...,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"select tasks: %w",
			err,
		)
	}

	defer rows.Close()

	var tasks []TaskModel

	for rows.Next() {
		var task TaskModel
		if err := rows.Scan(
			&task.ID,
			&task.Version,
			&task.Title,
			&task.Description,
			&task.Created_at,
			&task.Completed_at,
			&task.Completed,
			&task.AuthorUserID,
		); err != nil {
			return nil, fmt.Errorf(
				"scan tasks: %w",
				err,
			)
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"next rows: %w",
			err,
		)
	}

	return tasksDomainFromModels(tasks), nil

}
