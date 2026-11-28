package task

import (
	"fmt"
	"sync"
)

// Workspace defines the workspace for tasks
type Workspace struct {
	lock  sync.RWMutex
	tasks map[string]BaseTask
}

// NewWorkspace creates new workspace
func NewWorkspace() *Workspace {
	return &Workspace{
		tasks: map[string]BaseTask{},
	}
}

// taskExists checks if a task exists
func (workspace *Workspace) taskExists(
	taskName string,
) bool {
	_, exists := workspace.tasks[taskName]
	return exists
}

// addTask adds new task
func (workspace *Workspace) addTask(
	task BaseTask,
) {
	taskName := task.GetID()
	workspace.tasks[taskName] = task
}

// AddTask adds new task to the workspace
func (workspace *Workspace) AddTask(
	task BaseTask,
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
