package memory

import (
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
	taskExists := workspace.generationTaskExists(
		taskID,
	)
	if taskExists {
		return fmt.Errorf(
			"task id %s already exists",
			taskID,
		)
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
	isTaskExists := workspace.generationTaskExists(
		taskID,
	)
	if !isTaskExists {
		return nil, fmt.Errorf(
			"task with id %s does not exists",
			taskID,
		)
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
	taskExists := workspace.generationTaskExists(
		taskID,
	)
	if !taskExists {
		return fmt.Errorf(
			"task with id %s does not exists",
			taskID,
		)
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
	taskExists := workspace.generationTaskExists(
		taskID,
	)
	if !taskExists {
		return fmt.Errorf(
			"task with id %s does not exist",
			taskID,
		)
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
	generationTaskExists := workspace.generationTaskExists(
		taskID,
	)
	if !generationTaskExists {
		return fmt.Errorf(
			"task with id %s does not exists",
			taskID,
		)
	}
	workspace.Tasks[taskID].FinishSubtitleGeneration(
		data,
	)
	return nil
}
