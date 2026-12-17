package taskstransporthttp

import (
	"time"
	"todoapp-try1/internal/core/domain"
)

type TaskResponse struct {
	ID           int        `json:"id"`
	Version      int        `json:"version"`
	Title        string     `json:"title"`
	Description  *string    `json:"description"`
	AuthorUserID int        `json:"author_user_id"`
	Completed    bool       `json:"completed"`
	Created_at   time.Time  `json:"created_at"`
	Completed_at *time.Time `json:"completed_at"`
}

func tasksDTOFromDomains(tasksDomains []domain.Task) []TaskResponse {
	tasksDTO := make([]TaskResponse, len(tasksDomains))

	for i, taskDomain := range tasksDomains {
		tasksDTO[i] = taskDTOFromDomain(taskDomain)
	}

	return tasksDTO
}

func taskDomainFromDTO(taskDTO CreateTaskRequest) domain.Task {
	return domain.NewTaskUninitialized(
		taskDTO.Title,
		taskDTO.Description,
		taskDTO.AuthorUserID,
	)
}

func taskDTOFromDomain(task domain.Task) TaskResponse {
	return TaskResponse{
		ID:           task.ID,
		Version:      task.Version,
		Title:        task.Title,
		Description:  task.Description,
		AuthorUserID: task.AuthorUserID,
		Completed:    task.Completed,
		Created_at:   task.Created_at,
		Completed_at: task.Completed_at,
	}
}
