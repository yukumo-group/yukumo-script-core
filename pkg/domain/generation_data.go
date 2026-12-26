package domain

import (
	"bytes"
	"errors"
	"fmt"
	"slices"

	"github.com/asticode/go-astisub"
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

// ToString converts status to string
func (s Status) ToString() string {
	switch s {
	case Added:
		return "added"
	case Generating:
		return "generating"
	case Succeed:
		return "succeed"
	case Failed:
		return "failed"
	default:
		return "Undefined"
	}
}

// GeneratedData defines the data that is generated
type GeneratedData struct {
	State Status
	Data  []byte
	Err   error
}

// GeneratedSubtitle defines the substitute that is generated
type GeneratedSubtitle struct {
	State Status
	Data  *astisub.Subtitles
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

// NewGeneratedSubtitle creates an empty subtitle
func NewGeneratedSubtitle() *GeneratedSubtitle {
	return &GeneratedSubtitle{
		State: Added,
		Data:  nil,
		Err:   nil,
	}
}

// GenerationTaskStatus defines the status for generation task.
type GenerationTaskStatus struct {
	SubtitleResult *GeneratedSubtitle
	AudioResult    *GeneratedData
}

// NewGenerationTaskStatus creates new task status for generation
func NewGenerationTaskStatus() *GenerationTaskStatus {
	return &GenerationTaskStatus{
		SubtitleResult: NewGeneratedSubtitle(),
		AudioResult:    NewGeneratedData(),
	}
}

// StartGeneration marks the generation to start
func (status *GenerationTaskStatus) StartGeneration() {
	if status.SubtitleResult == nil {
		status.SubtitleResult = NewGeneratedSubtitle()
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
	status.AudioResult.Data = data
}

// FinishSubtitleGeneration finishes subtitle generation
func (status *GenerationTaskStatus) FinishSubtitleGeneration(
	subtitle *astisub.Subtitles,
) {
	if status.SubtitleResult == nil {
		status.SubtitleResult = NewGeneratedSubtitle()
	}
	status.SubtitleResult.State = Succeed
	status.SubtitleResult.Data = subtitle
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
		status.SubtitleResult = NewGeneratedSubtitle()
	}
	status.SubtitleResult.State = Failed
	status.SubtitleResult.Err = err
}

// GetSubtitleGenerationStatus checks out what phase it is in generation of subtitles
func (status *GenerationTaskStatus) GetSubtitleGenerationStatus() *Status {
	if status.SubtitleResult == nil {
		return nil
	}
	return &status.SubtitleResult.State
}

// GetAudioGenerationStatus checks out what phase it is in generation of audios
func (status *GenerationTaskStatus) GetAudioGenerationStatus() *Status {
	if status.AudioResult == nil {
		return nil
	}
	return &status.AudioResult.State
}

// GetAudioGenerationResult gets result for audio generation
func (status *GenerationTaskStatus) GetAudioGenerationResult() ([]byte, error) {
	audioStatus := status.GetAudioGenerationStatus()
	if audioStatus == nil || *audioStatus != Succeed {
		return nil, errors.New(
			"cannot get audio generation result in this stage",
		)
	}
	return slices.Clone(
		status.AudioResult.Data,
	), nil
}

// GetSubtitleGenerationResult gets result for subtitle generation
func (status *GenerationTaskStatus) GetSubtitleGenerationResult(
	subtityleType SubtitleType,
) ([]byte, error) {
	audioStatus := status.GetAudioGenerationStatus()
	if audioStatus == nil || *audioStatus != Succeed {
		return nil, errors.New(
			"cannot get subtitle generation result in this stage",
		)
	}
	subtitleData := status.SubtitleResult.Data
	if subtitleData == nil {
		return nil, errors.New(
			"generated subtitle cannot be nil",
		)
	}
	result := []byte{}
	bytesBuffer := bytes.NewBuffer(
		result,
	)
	switch subtityleType {
	case SRT:
		err := subtitleData.WriteToSRT(
			bytesBuffer,
		)
		if err != nil {
			return nil, err
		}
	case STL:
		err := subtitleData.WriteToSTL(
			bytesBuffer,
		)
		if err != nil {
			return nil, err
		}
	case SSAASS:
		err := subtitleData.WriteToSSA(
			bytesBuffer,
		)
		if err != nil {
			return nil, err
		}
	case WEBVTT:
		err := subtitleData.WriteToWebVTT(
			bytesBuffer,
		)
		if err != nil {
			return nil, err
		}
	case TTML:
		err := subtitleData.WriteToTTML(
			bytesBuffer,
		)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf(
			"subtityle type %s is not supported",
			subtityleType,
		)
	}
	return bytesBuffer.Bytes(), nil
}

// DisplayGenerationTaskStatus defines the display generation task status
type DisplayGenerationTaskStatus struct {
	Audio    Status
	Subtitle Status
}

// DisplayStatus displays the current status for the generation task
func (status *GenerationTaskStatus) DisplayStatus() (*DisplayGenerationTaskStatus, error) {
	audioStatus := status.GetAudioGenerationStatus()
	if audioStatus == nil {
		return nil, errors.New(
			"the audio generation status is not successfully fetched",
		)
	}
	subtitleStatus := status.GetSubtitleGenerationStatus()
	if subtitleStatus == nil {
		return nil, errors.New(
			"the subtitle generation status is not successfully fetched",
		)
	}
	return &DisplayGenerationTaskStatus{
		Audio:    *audioStatus,
		Subtitle: *subtitleStatus,
	}, nil
}
