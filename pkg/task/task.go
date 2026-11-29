package task

import (
	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
	"github.com/yukumo-group/yukumo-script-core/pkg/task/utils"
)

// BaseTask defines the interface for task
type BaseTask interface {
	GetID() string
	GetTaskType() consts.TaskType
	GetPreviewInfo() *utils.TaskPreviewInfo
}
