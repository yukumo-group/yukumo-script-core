package character

import (
	"github.com/yukumo-group/phontx/pkg/tone"
	"gopkg.in/yaml.v3"
)

// RawData defines the raw character
type RawData struct {
	DefaultSpeed *uint32       `yaml:"default_speed"`
	RawTone      *tone.RawTone `yaml:"raw_tone"`
}

// Data defines the converted data
type Data struct {
	DefaultSpeed *uint32
	Tone         *tone.Data
}

// NewCharacter creates new character
func NewCharacter(
	defaultSpeed *uint32,
	tone *tone.Data,
) *Data {
	return &Data{
		DefaultSpeed: defaultSpeed,
		Tone:         tone,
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
	var condition2 bool = true
	if (data.Tone == nil && another != nil) || (data.Tone != nil && another == nil) {
		condition2 = false
	}
	if data.Tone != nil && another.Tone != nil {
		condition2 = data.Tone.Equals(
			another.Tone,
		)
	}
	return condition1 && condition2
}
