package task

import (
	"github.com/yukumo-group/yukumo-script-core/pkg/config"
	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
	"github.com/yukumo-group/yukumo-script-core/pkg/generator"
)

// Template defines the interface for task
type Template interface {
	GetID() string
	GetTaskType() consts.TaskType
	GetPreviewInfo() *domain.TaskPreviewInfo
	SetFrontMatter(
		frontMatter *config.FrontMatter,
	)
	Generate(
		param *domain.SynthParam,
	) *generator.GenerationTaskParam
}
