package task

import (
	"fmt"
	"sync"

	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
	"github.com/yukumo-group/yukumo-script-core/pkg/task/template"
)

// Workspace defines the workspace for tasks
type Workspace struct {
	lock  sync.RWMutex
	tasks map[string]template.Task
}

// NewWorkspace creates new workspace
func NewWorkspace() *Workspace {
	return &Workspace{
		tasks: map[string]template.Task{},
	}
}

// taskExists checks if a task exists
func (workspace *Workspace) taskExists(
	taskID string,
) bool {
	_, exists := workspace.tasks[taskID]
	return exists
}

// addTask adds new task
func (workspace *Workspace) addTask(
	task template.Task,
) {
	taskName := task.GetID()
	workspace.tasks[taskName] = task
}

// AddTask adds new task to the workspace
func (workspace *Workspace) AddTask(
	task template.Task,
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
func (workspace *Workspace) TaskExists(
	taskID string,
) bool {
	workspace.lock.RLock()
	defer workspace.lock.RUnlock()
	taskExists := workspace.taskExists(
		taskID,
	)
	return taskExists
}

// GetPreviewInfoByTaskID gets the preview info for one single task by task id
func (workspace *Workspace) GetPreviewInfoByTaskID(
	taskID string,
) (*domain.TaskPreviewInfo, error) {
	workspace.lock.RLock()
	defer workspace.lock.RUnlock()
	taskExists := workspace.taskExists(
		taskID,
	)
	if !taskExists {
		return nil, fmt.Errorf(
			"task id %s does not exists",
			taskID,
		)
	}
	task := workspace.tasks[taskID]
	taskInfo := task.GetPreviewInfo()
	return taskInfo, nil
}

// GetAllTaskPreviewInfos gets preview info for all tasks
func (workspace *Workspace) GetAllTaskPreviewInfos() []*domain.TaskPreviewInfo {
	workspace.lock.RLock()
	defer workspace.lock.RUnlock()
	result := []*domain.TaskPreviewInfo{}
	for _, task := range workspace.tasks {
		previewInfo := task.GetPreviewInfo()
		result = append(result, previewInfo)
	}
	return result
}
