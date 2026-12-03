package sample

import (
	"sync"
	"time"

	"github.com/yukumo-group/yukumo-script-core/internal/ids"
	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
)

// Task defines the sample task
type Task struct {
	lock       sync.RWMutex
	ID         string
	TaskName   string
	CreateTime time.Time
}

// NewTask creates new sample task
func NewTask(
	taskName string,
) *Task {
	createTime := time.Now()
	id := ids.GenerateTaskID(
		createTime,
		consts.Sample,
	)
	return &Task{
		TaskName:   taskName,
		ID:         id,
		CreateTime: createTime,
	}
}

// GetID gets the id for task
func (task *Task) GetID() string {
	task.lock.RLock()
	defer task.lock.RUnlock()
	result := task.ID
	return result
}

// GetTaskType gets the type for the sample task
func (task *Task) GetTaskType() consts.TaskType {
	return consts.Sample
}

// GetPreviewInfo gets info for previewing
func (task *Task) GetPreviewInfo() *domain.TaskPreviewInfo {
	task.lock.RLock()
	defer task.lock.RUnlock()
	result := &domain.TaskPreviewInfo{
		CreateTime:  task.CreateTime,
		TaskName:    task.TaskName,
		TaskID:      task.ID,
		PreviewInfo: "This is a sample",
	}
	return result
}
