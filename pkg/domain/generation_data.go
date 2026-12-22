package domain

import (
	"slices"
)

// Status defines the status for generation
type Status int

const (
	// Added defines the status that it is added
	Added Status = iota
	// Generating defines the status that it is generating
	Generating
	// Succeed defines the status that it generated and successed
	Succeed
	// Failed defines the status that the generation is not successful
	Failed
)

// GeneratedData defines the data that is generated
type GeneratedData struct {
	State Status
	Data  []byte
	Err   error
}

// NewGeneratedData creates an empty generated data
func NewGeneratedData() *GeneratedData {
	return &GeneratedData{
		State: Added,
		Data:  nil,
		Err:   nil,
	}
}

// GenerationTaskStatus defines the status for generation task.
type GenerationTaskStatus struct {
	TaskID         string
	SubtitleResult *GeneratedData
	AudioResult    *GeneratedData
}

// NewGenerationTaskStatus creates new task status for generation
func NewGenerationTaskStatus(
	id string,
) *GenerationTaskStatus {
	return &GenerationTaskStatus{
		TaskID:         id,
		SubtitleResult: NewGeneratedData(),
		AudioResult:    NewGeneratedData(),
	}
}

// StartGeneration marks the generation to start
func (status *GenerationTaskStatus) StartGeneration() {
	if status.SubtitleResult == nil {
		status.SubtitleResult = NewGeneratedData()
	}
	status.SubtitleResult.State = Generating
	if status.AudioResult == nil {
		status.AudioResult = NewGeneratedData()
	}
	status.AudioResult.State = Generating
}

// FinishAudioGeneration finishes audio generation
func (status *GenerationTaskStatus) FinishAudioGeneration(
	data []byte,
) {
	if status.AudioResult == nil {
		status.AudioResult = NewGeneratedData()
	}
	status.AudioResult.State = Succeed
	status.AudioResult.Data = slices.Clone(
		data,
	)
}

// FinishSubtitleGeneration finishes subtitle generation
func (status *GenerationTaskStatus) FinishSubtitleGeneration(
	data []byte,
) {
	if status.SubtitleResult == nil {
		status.SubtitleResult = NewGeneratedData()
	}
	status.SubtitleResult.State = Succeed
	status.SubtitleResult.Data = slices.Clone(
		data,
	)
}

// AudioGenerationError finishes audio generation and throws an error
func (status *GenerationTaskStatus) AudioGenerationError(
	err error,
) {
	if status.AudioResult == nil {
		status.AudioResult = NewGeneratedData()
	}
	status.AudioResult.State = Failed
	status.AudioResult.Err = err
}

// SubtitleGenerationError finishes subtitle generation and throws an error
func (status *GenerationTaskStatus) SubtitleGenerationError(
	err error,
) {
	if status.SubtitleResult == nil {
		status.SubtitleResult = NewGeneratedData()
	}
	status.SubtitleResult.State = Failed
	status.SubtitleResult.Err = err
}
