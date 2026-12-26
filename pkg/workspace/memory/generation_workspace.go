package memory

import (
	"errors"
	"fmt"
	"sync"

	"github.com/asticode/go-astisub"
	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
)

// GenerationWorkspace defines the workspace for generation
type GenerationWorkspace struct {
	lock  sync.RWMutex
	Tasks map[string]*domain.GenerationTaskStatus
}

// NewGenerationWorkspace creates new workspace for generation
func NewGenerationWorkspace() *GenerationWorkspace {
	return &GenerationWorkspace{
		Tasks: map[string]*domain.GenerationTaskStatus{},
	}
}

// generationTaskExists checks if one generation task exists
func (workspace *GenerationWorkspace) generationTaskExists(
	taskID string,
) bool {
	_, exists := workspace.Tasks[taskID]
	return exists
}

// addTask adds task for generation
func (workspace *GenerationWorkspace) addTask(
	taskID string,
) {
	workspace.Tasks[taskID] = domain.NewGenerationTaskStatus()
}

// getTask gets certain task
func (workspace *GenerationWorkspace) getTask(
	taskID string,
) *domain.GenerationTaskStatus {
	return workspace.Tasks[taskID]
}

// validateTaskExists validates whether a task exists
func (workspace *GenerationWorkspace) validateTaskExists(
	taskID string,
) error {
	taskExists := workspace.generationTaskExists(
		taskID,
	)
	if taskExists {
		return fmt.Errorf(
			"task id %s already exists",
			taskID,
		)
	}
	return nil
}

// validateResultFetching checks whether the generation is in success status
func (workspace *GenerationWorkspace) validateResultFetching(
	taskID string,
) error {
	status := workspace.Tasks[taskID].GetAudioGenerationStatus()
	if status == nil {
		return errors.New(
			"the status cannot be nil",
		)
	}
	if *status != domain.Succeed {
		return fmt.Errorf(
			"the generation status is %s, which supposed to be %s",
			(*status).ToString(),
			domain.Succeed.ToString(),
		)
	}
	return nil
}

// GenerationTaskExists checks if one generation task exists
func (workspace *GenerationWorkspace) GenerationTaskExists(
	taskID string,
) bool {
	workspace.lock.RLock()
	defer workspace.lock.RUnlock()
	result := workspace.generationTaskExists(
		taskID,
	)
	return result
}

// AddTask adds task for workspace
func (workspace *GenerationWorkspace) AddTask(
	taskID string,
) error {
	workspace.lock.Lock()
	defer workspace.lock.Unlock()
	err := workspace.validateTaskExists(
		taskID,
	)
	if err != nil {
		return err
	}
	workspace.addTask(taskID)
	return nil
}

// GetTaskStatus gets the status for generation task for displaying
func (workspace *GenerationWorkspace) GetTaskStatus(
	taskID string,
) (*domain.DisplayGenerationTaskStatus, error) {
	workspace.lock.RLock()
	defer workspace.lock.RUnlock()
	err := workspace.validateTaskExists(
		taskID,
	)
	if err != nil {
		return nil, err
	}
	taskData := workspace.getTask(
		taskID,
	)
	result, err := taskData.DisplayStatus()
	return result, err
}

// GetAllTaskStatus gets status for all tasks
func (workspace *GenerationWorkspace) GetAllTaskStatus() (map[string]*domain.DisplayGenerationTaskStatus, error) {
	workspace.lock.RLock()
	defer workspace.lock.RUnlock()
	result := map[string]*domain.DisplayGenerationTaskStatus{}
	for taskID, data := range workspace.Tasks {
		displayData, err := data.DisplayStatus()
		if err != nil {
			return nil, err
		}
		result[taskID] = displayData
	}
	return result, nil
}

// StartGeneration starts generation for a generation task
func (workspace *GenerationWorkspace) StartGeneration(
	taskID string,
) error {
	workspace.lock.Lock()
	defer workspace.lock.Unlock()
	err := workspace.validateTaskExists(
		taskID,
	)
	if err != nil {
		return err
	}
	workspace.Tasks[taskID].StartGeneration()
	return nil
}

// SubmitAudioGenerationResult submits audio generation result
func (workspace *GenerationWorkspace) SubmitAudioGenerationResult(
	taskID string,
	data []byte,
) error {
	workspace.lock.Lock()
	defer workspace.lock.Unlock()
	err := workspace.validateTaskExists(
		taskID,
	)
	if err != nil {
		return err
	}
	workspace.Tasks[taskID].FinishAudioGeneration(
		data,
	)
	return nil
}

// SubmitSubtitleGenerationResult submits result for subtitle
func (workspace *GenerationWorkspace) SubmitSubtitleGenerationResult(
	taskID string,
	data *astisub.Subtitles,
) error {
	workspace.lock.Lock()
	defer workspace.lock.Unlock()
	err := workspace.validateTaskExists(
		taskID,
	)
	if err != nil {
		return err
	}
	workspace.Tasks[taskID].FinishSubtitleGeneration(
		data,
	)
	return nil
}

// GetGeneratedAudio gets the audio data for generation
func (workspace *GenerationWorkspace) GetGeneratedAudio(
	taskID string,
) ([]byte, error) {
	workspace.lock.RLock()
	defer workspace.lock.RUnlock()
	err := workspace.validateTaskExists(
		taskID,
	)
	if err != nil {
		return nil, err
	}
	err = workspace.validateResultFetching(
		taskID,
	)
	if err != nil {
		return nil, err
	}
	result, err := workspace.Tasks[taskID].GetAudioGenerationResult()
	return result, err
}

// GetGeneratedSubtitle gets the generates subtitle
func (workspace *GenerationWorkspace) GetGeneratedSubtitle(
	taskID string,
	subtitleType domain.SubtitleType,
) ([]byte, error) {
	workspace.lock.RLock()
	defer workspace.lock.RUnlock()
	err := workspace.validateTaskExists(
		taskID,
	)
	if err != nil {
		return nil, err
	}
	err = workspace.validateResultFetching(
		taskID,
	)
	if err != nil {
		return nil, err
	}
	result, err := workspace.Tasks[taskID].GetSubtitleGenerationResult(
		subtitleType,
	)
	return result, err
}

// SubmitErrorForAudioGeneration submits error for audio generation
func (workspace *GenerationWorkspace) SubmitErrorForAudioGeneration(
	taskID string,
	errorForSubmission error,
) error {
	workspace.lock.Lock()
	defer workspace.lock.Unlock()
	err := workspace.validateTaskExists(
		taskID,
	)
	if err != nil {
		return err
	}
	workspace.Tasks[taskID].SubtitleGenerationError(
		errorForSubmission,
	)
	return nil
}

// SubmitErrorForSubtitleGeneration submits error for subtitle generation
func (workspace *GenerationWorkspace) SubmitErrorForSubtitleGeneration(
	taskID string,
	errorForSubmission error,
) error {
	workspace.lock.Lock()
	defer workspace.lock.Unlock()
	err := workspace.validateTaskExists(
		taskID,
	)
	if err != nil {
		return err
	}
	workspace.Tasks[taskID].SubtitleGenerationError(
		errorForSubmission,
	)
	return nil
}
