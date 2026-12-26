package workspace

import (
	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
	"github.com/yukumo-group/yukumo-script-core/pkg/task"
)

// TaskWorkspace defines the methods for a task workspace
type TaskWorkspace interface {
	AddTask(
		task task.Template,
	) error
	TaskExists(
		taskID string,
	) bool
	GetPreviewInfoByTaskID(
		taskID string,
	) (*domain.TaskPreviewInfo, error)
	GetAllTaskPreviewInfos() []*domain.TaskPreviewInfo
}

// GenerationWorkspace defines the methods for a generation workspace
type GenerationWorkspace interface {
	AddTask(
		taskID string,
	) error
	GetTaskStatus(
		taskID string,
	) (*domain.DisplayGenerationTaskStatus, error)
	GenerationTaskExists(
		taskID string,
	) bool
	GetAllTaskStatus() (map[string]*domain.DisplayGenerationTaskStatus, error)
	SubmitAudioGenerationResult(
		taskID string,
		data []byte,
	) error
	StartGeneration(
		taskID string,
	) error
	GetGeneratedAudio(
		taskID string,
	) ([]byte, error)
	GetGeneratedSubtitle(
		taskID string,
		subtitleType domain.SubtitleType,
	) ([]byte, error)
	SubmitErrorForAudioGeneration(
		taskID string,
		errorForSubmission error,
	) error
	SubmitErrorForSubtitleGeneration(
		taskID string,
		errorForSubmission error,
	) error
}
