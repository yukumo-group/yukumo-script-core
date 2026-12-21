package character

import (
	"maps"

	"github.com/yukumo-group/phontx/pkg/tone"
	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
	"gopkg.in/yaml.v3"
)

// RawData defines the raw character
type RawData struct {
	DefaultSpeed   *uint32        `yaml:"default_speed"`
	RawTone        *tone.RawTone  `yaml:"tone"`
	CustomToneName *string        `yaml:"custom_tone_name"`
	Metadata       map[string]any `yaml:"metadata"`
}

// Data defines the converted data
type Data struct {
	domain.StructWithMetadata
	DefaultSpeed   *uint32
	Tone           *tone.Data
	CustomToneName *string
}

// NewCharacter creates new character
func NewCharacter(
	defaultSpeed *uint32,
	tone *tone.Data,
	customToneName *string,
) *Data {
	result := &Data{
		DefaultSpeed:   defaultSpeed,
		Tone:           tone,
		CustomToneName: customToneName,
	}
	result.BindMetadata(
		map[string]any{},
	)
	return result
}

// RawCharacterFromYAML gets raw character config from yaml
func RawCharacterFromYAML(
	binaryData []byte,
) (*RawData, error) {
	result := &RawData{}
	err := yaml.Unmarshal(
		binaryData,
		&result,
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Convert converts raw data to real data
func (raw *RawData) Convert() (*Data, error) {
	result := &Data{
		DefaultSpeed: raw.DefaultSpeed,
		Metadata:     maps.Clone(raw.Metadata),
	}
	if raw.RawTone != nil {
		convertedTone, err := raw.RawTone.FromRawToneToPhontx()
		if err != nil {
			return nil, err
		}
		result.Tone = convertedTone
	}
	result.BindMetadata(
		raw.Metadata,
	)
	return result, nil
}

// Equals checks if two converted datas are the same
func (data *Data) Equals(
	another *Data,
) bool {
	condition1 := data.DefaultSpeed == another.DefaultSpeed
	var condition2 = true
	toneForData := data.GetTone()
	toneForAnother := another.GetTone()
	if (toneForData == nil && toneForAnother != nil) ||
		(toneForData != nil && toneForAnother == nil) {
		condition2 = false
	}
	if toneForData != nil && toneForAnother != nil {
		condition2 = toneForData.Equals(
			toneForAnother,
		)
	}
	return condition1 && condition2
}

// GetTone gets the tone stored in the data
func (data *Data) GetTone() *tone.Data {
	if data.Tone != nil {
		return data.Tone.Copy()
	}
	return nil
}

// Copy copies character
func (data *Data) Copy() *Data {
	result := &Data{
		Tone: data.GetTone(),
	}
	if data.DefaultSpeed != nil {
		copiedDefaultSpeed := *data.DefaultSpeed
		result.DefaultSpeed = &copiedDefaultSpeed
	}
	if data.CustomToneName != nil {
		copiedCustomToneName := *data.CustomToneName
		result.CustomToneName = &copiedCustomToneName
	}
	if data.Metadata != nil {
		copiedMetadata := maps.Clone(
			data.Metadata,
		)
		result.Metadata = copiedMetadata
	}
	return result
}
