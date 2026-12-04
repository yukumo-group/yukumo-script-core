package config

import (
	"fmt"
	"sync"

	"github.com/yukumo-group/yukumo-script-core/pkg/character"
	"gopkg.in/yaml.v3"
)

// RawFrontMatter defines the basic configuration by raw
type RawFrontMatter struct {
	TaskDefaultSpeed *uint32                       `yaml:"task_default_speed"`
	RawCharacters    map[string]*character.RawData `yaml:"characters"`
}

// FrontMatter defines the front matter after converted
type FrontMatter struct {
	lock             sync.RWMutex
	TaskDefaultSpeed *uint32
	Characters       map[string]*character.Data
}

// NewFrontMatter creates new front matter
func NewFrontMatter() *FrontMatter {
	return &FrontMatter{
		Characters: map[string]*character.Data{},
	}
}

// FromYAMLBinaryData creates front matter from binary data of yaml file
func FromYAMLBinaryData(
	binaryData []byte,
) (*FrontMatter, error) {
	result := NewFrontMatter()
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

// addCharacter adds character withou locking
func (frontMatter *FrontMatter) addCharacter(
	characterName string,
	characterData *character.Data,
) {
	frontMatter.Characters[characterName] = characterData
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
