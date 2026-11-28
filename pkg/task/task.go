package task

import (
	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
)

// BaseTask defines the interface for task
type BaseTask interface {
	GetName() string
	GetID() string
	GetTaskType() consts.TaskType
}
