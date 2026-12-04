package domain

import (
	"time"

	"github.com/yukumo-group/yukumo-script-core/pkg/config"
	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
)

// TaskPreviewInfo defines the preview info for task
type TaskPreviewInfo struct {
	CreateTime  time.Time
	TaskName    string
	TaskID      string
	PreviewInfo string
}

// Equals checks if two preview infos are the esame
func (info *TaskPreviewInfo) Equals(
	another *TaskPreviewInfo,
) bool {
	return info.CreateTime.Equal(another.CreateTime) &&
		info.TaskName == another.TaskName &&
		info.TaskID == another.TaskID &&
		info.PreviewInfo == another.PreviewInfo
}

// Task defines the interface for task
type Task interface {
	GetID() string
	GetTaskType() consts.TaskType
	GetPreviewInfo() *TaskPreviewInfo
	SetFrontMatter(
		frontMatter *config.FrontMatter,
	)
}
