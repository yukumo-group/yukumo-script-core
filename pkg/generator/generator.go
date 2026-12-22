package generator

import (
	"github.com/yukumo-group/phontx/pkg/aqdata"
	"github.com/yukumo-group/phontx/pkg/synth"
	"github.com/yukumo-group/phontx/pkg/tone"
)

// SingleGenerationTaskParam defines the params for generation tasks
type SingleGenerationTaskParam struct {
	AqVersion    aqdata.AquesVersion
	OriginalText string
	SynthParam   *synth.Param
	Tone         *tone.Data
	Sequence     int
}

// GenerationTaskParam defines the final param for generation tasks
type GenerationTaskParam struct {
	Params []*SingleGenerationTaskParam
}
