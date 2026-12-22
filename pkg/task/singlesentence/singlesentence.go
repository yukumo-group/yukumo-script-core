package singlesentence

import (
	"sync"
	"time"

	"github.com/yukumo-group/yukumo-script-core/internal/ids"
	"github.com/yukumo-group/yukumo-script-core/pkg/config"
	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
)

// Task defines the data for single sentence
type Task struct {
	domain.StructWithMetadata
	lock       sync.RWMutex
	CreateTime time.Time
	ID         string
	TaskName   string
	TaskSpeed  *uint32
	config     *config.FrontMatter
}

// NewTask creates new task
func NewTask(
	taskName string,
) *Task {
	createTime := time.Now()
	id := ids.GenerateTaskID(
		createTime,
		consts.SingleSentence,
	)
	return &Task{
		ID:         id,
		TaskName:   taskName,
		CreateTime: createTime,
	}
}

// GetID gets id for task
func (task *Task) GetID() string {
	task.lock.RLock()
	defer task.lock.RUnlock()
	result := task.TaskName
	return result
}

// SetFrontMatter sets the config (frontmatter) for single sentence task
func (task *Task) SetFrontMatter(
	frontMatter *config.FrontMatter,
) {
	task.lock.Lock()
	defer task.lock.Unlock()
	task.config = frontMatter
}
