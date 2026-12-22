package domain

import (
	"github.com/yukumo-group/phontx/pkg/aqdata"
	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
)

// SynthParam defines the param for synthesis
type SynthParam struct {
	LanguageSelected consts.Language
	VersionUsed      aqdata.AquesVersion
	Volume           uint32
	// Defualt false
	UseChineseHeteronym bool
}
