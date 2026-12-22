package generator

import (
	"github.com/yukumo-group/phontx/pkg/aqdata"
	"github.com/yukumo-group/phontx/pkg/synth"
	"github.com/yukumo-group/phontx/pkg/tone"
)

// SingleTaskParam defines the params for task
type SingleTaskParam struct {
	AqVersion  aqdata.AquesVersion
	SynthParam *synth.Param
	Tone       *tone.Data
}

// TaskParam defines the final param for tasks
type TaskParam struct {
	Params []*SingleTaskParam
}
