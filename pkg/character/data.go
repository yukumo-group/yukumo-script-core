package character

import (
	"github.com/yukumo-group/phontx/pkg/tone"
	"gopkg.in/yaml.v3"
)

// RawData defines the raw character
type RawData struct {
	DefaultSpeed   *uint32       `yaml:"default_speed"`
	RawTone        *tone.RawTone `yaml:"tone"`
	CustomToneName *string       `yaml:"custom_tone_name"`
}

// Data defines the converted data
type Data struct {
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
	return &Data{
		DefaultSpeed:   defaultSpeed,
		Tone:           tone,
		CustomToneName: customToneName,
	}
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
	convertedTone, err := raw.RawTone.FromRawToneToPhontx()
	if err != nil {
		return nil, err
	}
	return &Data{
		DefaultSpeed: raw.DefaultSpeed,
		Tone:         convertedTone,
	}, nil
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
