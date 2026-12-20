package statistics_postgres_repository

import (
	"time"
	"todoapp-try1/internal/core/domain"
)

type TaskModel struct {
	ID           int
	Version      int
	Title        string
	Description  *string
	Completed    bool
	Created_at   time.Time
	Completed_at *time.Time
	AuthorUserID int
}

func tasksDomainFromModels(tasksModel []TaskModel) []domain.Task {
	tasksDomain := make([]domain.Task, len(tasksModel))

	for i, taskModel := range tasksModel {
		tasksDomain[i] = domain.NewTask(
			taskModel.ID,
			taskModel.Version,
			taskModel.Title,
			taskModel.Description,
			taskModel.Created_at,
			taskModel.Completed_at,
			taskModel.Completed,
			taskModel.AuthorUserID,
		)
	}

	return tasksDomain
}
