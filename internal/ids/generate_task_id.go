package ids

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
)

// GenerateTaskID generates id for a task
func GenerateTaskID(
	taskCreateTime time.Time,
	taskType consts.TaskType,
) string {
	id := uuid.NewString()
	return fmt.Sprintf(
		"%s:%s-%d",
		taskType,
		id,
		taskCreateTime.UnixNano(),
	)
}

// GenerateGenerationTaskID generates id for a generation task
func GenerateGenerationTaskID() string {
	id := uuid.NewString()
	return fmt.Sprintf(
		"Gen:%s-%d",
		id,
		time.Now().UnixNano(),
	)
}
