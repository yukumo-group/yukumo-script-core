package config

import (
	"os"
	"testing"

	"github.com/yukumo-group/phontx/pkg/aqdata"
	"github.com/yukumo-group/phontx/pkg/tone"
	"github.com/yukumo-group/yukumo-script-core/pkg/character"
)

// TestFrontMatter tests functions related to front matter
func TestFrontMatter(t *testing.T) {
	t.Parallel()
	resultTone := tone.NewData().SetAq1Preset(
		aqdata.Aq1F1,
	).SetAq10Preset(
		aqdata.Aq10F1,
	).SetAq2Preset(
		aqdata.Aq2AqF1c,
	)
	characterName := "114514"
	newCharacter := character.NewCharacter(
		nil,
		resultTone,
	)
	newFrontMatter := NewFrontMatter()
	err := newFrontMatter.AddCharacter(
		characterName,
		newCharacter,
	)
	if err != nil {
		t.Fatal(err)
	}
	characterFetched, err := newFrontMatter.GetCharacter(
		characterName,
	)
	if err != nil {
		t.Fatal(err)
	}
	charactersSame := newCharacter.Equals(
		characterFetched,
	)
	if !charactersSame {
		t.Fatal(
			"expected two characters to be the same",
		)
	}
}

// TestLoadingFrontMatterFromYAML tests loading front matter from yaml
func TestLoadingFrontMatterFromYAML(t *testing.T) {
	t.Parallel()
	const testDataPath string = "./testdata/testdata.yaml"
	data, err := os.ReadFile(
		testDataPath,
	)
	if err != nil {
		t.Fatal(err)
	}
	loadedFrontMatter, err := FromYAMLBinaryData(
		data,
	)
	if err != nil {
		t.Fatal(err)
	}
	characterFetched, err := loadedFrontMatter.GetCharacter(
		"remilia",
	)
	if err != nil {
		t.Fatal(err)
	}
	if characterFetched.DefaultSpeed == nil {
		t.Fatal(
			"expected the default speed for character does not change",
		)
	}
}
