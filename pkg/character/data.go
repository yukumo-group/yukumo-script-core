package character

import (
	"github.com/yukumo-group/phontx/pkg/tone"
	"gopkg.in/yaml.v3"
)

// RawData defines the raw character
type RawData struct {
	DefaultSpeed *uint64       `yaml:"default_speed"`
	RawTone      *tone.RawTone `yaml:"raw_tone"`
}

// Data defines the converted data
type Data struct {
	DefaultSpeed *uint64
	Tone         *tone.Data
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
