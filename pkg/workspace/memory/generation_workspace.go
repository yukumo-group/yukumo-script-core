package memory

import (
	"sync"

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
