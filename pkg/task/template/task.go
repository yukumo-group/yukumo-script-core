package template

import (
	"context"

	"github.com/yukumo-group/yukumo-script-core/pkg/config"
	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
)

// Task defines the interface for task
type Task interface {
	GetID() string
	GetTaskType() consts.TaskType
	GetPreviewInfo() *domain.TaskPreviewInfo
	SetFrontMatter(
		frontMatter *config.FrontMatter,
	)
	Generate(
		ctx context.Context,
		param *domain.SynthParam,
	) ([]byte, error)
}
