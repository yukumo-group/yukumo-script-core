package config

import (
	"sync"

	"github.com/yukumo-group/yukumo-script-core/pkg/character"
)

// RawFrontMatter defines the basic configuration by raw
type RawFrontMatter struct {
	RawCharacters map[string]*character.RawData
}

// FrontMatter defines the front matter after converted
type FrontMatter struct {
	lock       sync.RWMutex
	Characters map[string]*character.Data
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
