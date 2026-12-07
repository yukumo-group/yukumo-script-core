package config

import (
	"fmt"
	"sync"

	"github.com/yukumo-group/phontx/pkg/tone"
	"github.com/yukumo-group/yukumo-script-core/pkg/character"
	"gopkg.in/yaml.v3"
)

// RawFrontMatter defines the basic configuration by raw
type RawFrontMatter struct {
	TaskDefaultSpeed *uint32                       `yaml:"task_default_speed"`
	PredefinedTones  map[string]*tone.RawTone      `yaml:"predefined_tones"`
	RawCharacters    map[string]*character.RawData `yaml:"characters"`
}

// FrontMatter defines the front matter after converted
type FrontMatter struct {
	lock             sync.RWMutex
	TaskDefaultSpeed *uint32
	PredefinedTones  map[string]*tone.Data
	Characters       map[string]*character.Data
}

// NewFrontMatter creates new front matter
func NewFrontMatter() *FrontMatter {
	return &FrontMatter{
		Characters:      map[string]*character.Data{},
		PredefinedTones: map[string]*tone.Data{},
	}
}

// FromYAMLBinaryData creates front matter from binary data of yaml file
func FromYAMLBinaryData(
	binaryData []byte,
) (*RawFrontMatter, error) {
	result := &RawFrontMatter{}
	err := yaml.Unmarshal(
		binaryData,
		&result,
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Convert converts the raw front matter to converted
func (frontMatter *RawFrontMatter) Convert() (*FrontMatter, error) {
	result := &FrontMatter{
		Characters: map[string]*character.Data{},
	}
	for characterName, characterData := range frontMatter.RawCharacters {
		convertedData, err := characterData.Convert()
		if err != nil {
			return nil, err
		}
		result.Characters[characterName] = convertedData
	}
	return result, nil
}

// characterExists checks if a character exists without locking
func (frontMatter *FrontMatter) characterExists(
	characterName string,
) bool {
	_, exists := frontMatter.Characters[characterName]
	return exists
}

// getCharacter gets the character by character name without locking
func (frontMatter *FrontMatter) getCharacter(
	characterName string,
) *character.Data {
	return frontMatter.Characters[characterName]
}

// addCharacter adds character without locking
func (frontMatter *FrontMatter) addCharacter(
	characterName string,
	characterData *character.Data,
) {
	frontMatter.Characters[characterName] = characterData
}

// toneExists checks if the tone exists
func (frontMatter *FrontMatter) toneExists(
	toneName string,
) bool {
	_, exists := frontMatter.PredefinedTones[toneName]
	return exists
}

// getTone gets the tone without locking
func (frontMatter *FrontMatter) getTone(
	toneName string,
) *tone.Data {
	selectedTone := frontMatter.PredefinedTones[toneName]
	return selectedTone
}

// addTone adds tone without locking
func (frontMatter *FrontMatter) addTone(
	toneName string,
	toneData *tone.Data,
) {
	addData := toneData.Copy()
	frontMatter.PredefinedTones[toneName] = addData
}

// GetCharacter gets the character
func (frontMatter *FrontMatter) GetCharacter(
	characterName string,
) (*character.Data, error) {
	frontMatter.lock.RLock()
	defer frontMatter.lock.RUnlock()
	characterExists := frontMatter.characterExists(
		characterName,
	)
	if !characterExists {
		return nil, fmt.Errorf(
			"character with name %s does not exists",
			characterName,
		)
	}
	result := frontMatter.getCharacter(characterName)
	return result, nil
}

// AddCharacter adds new character
func (frontMatter *FrontMatter) AddCharacter(
	characterName string,
	characterData *character.Data,
) error {
	frontMatter.lock.Lock()
	defer frontMatter.lock.Unlock()
	characterExists := frontMatter.characterExists(
		characterName,
	)
	if characterExists {
		return fmt.Errorf(
			"character with name %s already exists",
			characterName,
		)
	}
	frontMatter.addCharacter(
		characterName,
		characterData,
	)
	return nil
}

// GetCharacterTone gets character tone
func (frontMatter *FrontMatter) GetCharacterTone(
	characterName string,
) (*tone.Data, error) {
	frontMatter.lock.RLock()
	defer frontMatter.lock.RUnlock()
	characterExists := frontMatter.characterExists(
		characterName,
	)
	if !characterExists {
		return nil, fmt.Errorf(
			"character with name %s does not exist",
			characterName,
		)
	}
	characterData := frontMatter.getCharacter(
		characterName,
	)
	characterTone := characterData.GetTone()
	toneName := characterData.CustomToneName
	if characterTone != nil {
		return characterTone, nil
	}
	if toneName != nil {
		toneExists := frontMatter.toneExists(
			*toneName,
		)
		if !toneExists {
			return nil, fmt.Errorf(
				"predefined tone with name %s does not exist",
				*toneName,
			)
		}
		toneData := frontMatter.getTone(
			*toneName,
		)
		result := toneData.Copy()
		return result, nil
	}
	return nil, fmt.Errorf(
		"the data for the character %s is invalid, both custom tone name and tone data is not defined",
		characterName,
	)
}

// AddTone adds new tone to the front matter
func (frontMatter *FrontMatter) AddTone(
	toneName string,
	toneData *tone.Data,
) error {
	frontMatter.lock.Lock()
	defer frontMatter.lock.Unlock()
	toneExists := frontMatter.toneExists(
		toneName,
	)
	if toneExists {
		return fmt.Errorf(
			"tone with name %s already exist",
			toneName,
		)
	}
	frontMatter.addTone(
		toneName,
		toneData,
	)
	return nil
}
