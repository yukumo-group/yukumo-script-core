package memory

import (
	"fmt"
	"sync"

	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
	"github.com/yukumo-group/yukumo-script-core/pkg/task"
)

// TaskWorkspace defines the workspace for tasks
type TaskWorkspace struct {
	lock  sync.RWMutex
	tasks map[string]task.Template
}

// NewWorkspace creates new workspace
func NewWorkspace() *TaskWorkspace {
	return &TaskWorkspace{
		tasks: map[string]task.Template{},
	}
}

// taskExists checks if a task exists
func (w *TaskWorkspace) taskExists(
	taskID string,
) bool {
	_, exists := w.tasks[taskID]
	return exists
}

// addTask adds new task
func (w *TaskWorkspace) addTask(
	task task.Template,
) {
	taskName := task.GetID()
	w.tasks[taskName] = task
}

// AddTask adds new task to the workspace
func (workspace *TaskWorkspace) AddTask(
	task task.Template,
) error {
	workspace.lock.Lock()
	defer workspace.lock.Unlock()
	taskExists := workspace.taskExists(
		task.GetID(),
	)
	if taskExists {
		return fmt.Errorf(
			"task with id %s already exists",
			task.GetID(),
		)
	}
	workspace.addTask(task)
	return nil
}

// TaskExists checks if task with id exists
func (w *TaskWorkspace) TaskExists(
	taskID string,
) bool {
	w.lock.RLock()
	defer w.lock.RUnlock()
	taskExists := w.taskExists(
		taskID,
	)
	return taskExists
}

// GetPreviewInfoByTaskID gets the preview info for one single task by task id
func (w *TaskWorkspace) GetPreviewInfoByTaskID(
	taskID string,
) (*domain.TaskPreviewInfo, error) {
	w.lock.RLock()
	defer w.lock.RUnlock()
	taskExists := w.taskExists(
		taskID,
	)
	if !taskExists {
		return nil, fmt.Errorf(
			"task id %s does not exists",
			taskID,
		)
	}
	task := w.tasks[taskID]
	taskInfo := task.GetPreviewInfo()
	return taskInfo, nil
}

// GetAllTaskPreviewInfos gets preview info for all tasks
func (w *TaskWorkspace) GetAllTaskPreviewInfos() []*domain.TaskPreviewInfo {
	w.lock.RLock()
	defer w.lock.RUnlock()
	result := []*domain.TaskPreviewInfo{}
	for _, task := range w.tasks {
		previewInfo := task.GetPreviewInfo()
		result = append(result, previewInfo)
	}
	return result
}
