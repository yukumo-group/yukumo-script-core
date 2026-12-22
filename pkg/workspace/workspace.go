package workspace

import (
	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
	"github.com/yukumo-group/yukumo-script-core/pkg/task"
)

// TaskWorkspace defines the methods for a task workspace
type TaskWorkspace interface {
	AddTask(
		task task.Template,
	) error
	TaskExists(
		taskID string,
	) bool
	GetPreviewInfoByTaskID(
		taskID string,
	) (*domain.TaskPreviewInfo, error)
	GetAllTaskPreviewInfos() []*domain.TaskPreviewInfo
}

// GenerationWorkspace defines the methods for a generation workspace
type GenerationWorkspace interface {
}
