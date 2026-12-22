package config

import (
	"fmt"
	"sync"

	"github.com/yukumo-group/phontx/pkg/tone"
	"github.com/yukumo-group/yukumo-script-core/pkg/character"
	"github.com/yukumo-group/yukumo-script-core/pkg/domain"
	"gopkg.in/yaml.v3"
)

// RawFrontMatter defines the basic configuration by raw
type RawFrontMatter struct {
	TaskDefaultSpeed *uint32                       `yaml:"task_default_speed"`
	PredefinedTones  map[string]*tone.RawTone      `yaml:"predefined_tones"`
	RawCharacters    map[string]*character.RawData `yaml:"characters"`
	Metadata         map[string]any                `yaml:"metadata"`
}

// FrontMatter defines the front matter after converted
type FrontMatter struct {
	domain.StructWithMetadata
	lock             sync.RWMutex
	TaskDefaultSpeed *uint32
	PredefinedTones  map[string]*tone.Data
	Characters       map[string]*character.Data
}

// NewFrontMatter creates new front matter
func NewFrontMatter() *FrontMatter {
	result := &FrontMatter{
		Characters:      map[string]*character.Data{},
		PredefinedTones: map[string]*tone.Data{},
	}
	result.BindMetadata(
		map[string]any{},
	)
	return result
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
	result := frontMatter.Characters[characterName].Copy()
	return result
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
	selectedTone := frontMatter.PredefinedTones[toneName].Copy()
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

// getCharacterTone gets the tone of character without locking.
// Returns data and whether it is found
func (frontMatter *FrontMatter) getCharacterTone(
	characterName string,
) (*tone.Data, bool) {
	characterData := frontMatter.getCharacter(
		characterName,
	)
	if characterData == nil {
		return nil, false
	}
	toneData := characterData.GetTone()
	if toneData != nil {
		return toneData, true
	}
	if characterData.CustomToneName != nil {
		toneExists := frontMatter.toneExists(
			*characterData.CustomToneName,
		)
		if toneExists {
			toneData := frontMatter.getTone(
				*characterData.CustomToneName,
			)
			return toneData, true
		}
	}
	return nil, false
}

// WithDefaultSpeed sets defualt speed
func (frontMatter *FrontMatter) WithDefaultSpeed(
	defaultSpeedForFrontMatter uint32,
) *FrontMatter {
	frontMatter.TaskDefaultSpeed = &defaultSpeedForFrontMatter
	return frontMatter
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
	toneData, characterToneExists := frontMatter.getCharacterTone(
		characterName,
	)
	if !characterToneExists {
		return nil, fmt.Errorf(
			"character %s does not have a valid tone",
			characterName,
		)
	}
	return toneData, nil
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

// GetSpeedByIdentifier gets the speed for generation by identifier(character name or tone name)
func (frontMatter *FrontMatter) GetSpeedByIdentifier(
	identifier string,
) uint32 {
	frontMatter.lock.RLock()
	defer frontMatter.lock.RUnlock()
	characterExists := frontMatter.characterExists(
		identifier,
	)
	if characterExists {
		characterFetched := frontMatter.getCharacter(
			identifier,
		)
		if characterFetched.DefaultSpeed != nil {
			return *characterFetched.DefaultSpeed
		}
	}
	if frontMatter.TaskDefaultSpeed != nil {
		return *frontMatter.TaskDefaultSpeed
	}
	return 100
}

// GetToneByIdentifier gets tone by character name or tone name
func (frontMatter *FrontMatter) GetToneByIdentifier(
	identifier string,
) (*tone.Data, error) {
	frontMatter.lock.RLock()
	defer frontMatter.lock.RUnlock()
	characterExists := frontMatter.characterExists(
		identifier,
	)
	if characterExists {
		toneData, toneValid := frontMatter.getCharacterTone(
			identifier,
		)
		if !toneValid {
			return nil, fmt.Errorf(
				"identifier %s cannot get a valid tone",
				identifier,
			)
		}
		return toneData, nil
	}
	toneExists := frontMatter.toneExists(
		identifier,
	)
	if toneExists {
		toneData := frontMatter.getTone(
			identifier,
		)
		return toneData, nil
	}
	return nil, fmt.Errorf(
		"cannot find the available tone for identifier %s",
		identifier,
	)
}

// Copy copies front matter
func (frontMatter *FrontMatter) Copy() *FrontMatter {
	frontMatter.lock.RLock()
	defer frontMatter.lock.RUnlock()
	result := &FrontMatter{
		TaskDefaultSpeed: frontMatter.TaskDefaultSpeed,
	}
	return result
}
