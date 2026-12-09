package config

import (
	"os"
	"testing"

	"github.com/yukumo-group/phontx/pkg/aqdata"
	"github.com/yukumo-group/phontx/pkg/tone"
	"github.com/yukumo-group/yukumo-script-core/internal/testutils"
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
		nil,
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
	// Prepare data
	exampleRemiliaData := tone.NewData().SetAq1Preset(
		aqdata.Aq1F1,
	).SetAq2Preset(
		aqdata.Aq2AqYukkuri,
	).SetAq10Preset(
		aqdata.Aq10F1,
	)
	// load data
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
	convertedFrontMatter, err := loadedFrontMatter.Convert()
	if err != nil {
		t.Fatal(err)
	}
	// Checks character data
	characterFetched, err := convertedFrontMatter.GetCharacter(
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
	if *characterFetched.DefaultSpeed != 100 {
		t.Fatalf(
			"expected the default speed to be %d, got %d",
			100,
			*characterFetched.DefaultSpeed,
		)
	}
	toneFetched := characterFetched.GetTone()
	isToneSameAsPreparedData := toneFetched.Equals(
		exampleRemiliaData,
	)
	if !isToneSameAsPreparedData {
		displayedExampleData, err := testutils.DisplayStruct(
			"PreparedData:",
			exampleRemiliaData,
		)
		if err != nil {
			t.Fatal(err)
		}
		t.Error(displayedExampleData)
		fetchedDataDisplayer, err := testutils.DisplayStruct(
			"FetchedData:",
			toneFetched,
		)
		if err != nil {
			t.Fatal(err)
		}
		t.Error(fetchedDataDisplayer)
		t.Fatal(
			"the fetched data is not the same as the prepared data",
		)
	}
}

// TestGettingToneWithOnlyCustomToneName tests the fetching of tone if only custom tone name is defined in certain character
func TestGettingToneWithOnlyCustomToneName(t *testing.T) {
	t.Parallel()
	testTone := tone.NewData().SetAq1Preset(
		aqdata.Aq1F1,
	).SetAq2Preset(
		aqdata.Aq2AqDefo1,
	).SetAq10Preset(
		aqdata.Aq10F1,
	)
	newFrontMatter := NewFrontMatter()
	toneName := "test"
	err := newFrontMatter.AddTone(
		toneName,
		testTone,
	)
	if err != nil {
		t.Fatal(err)
	}
	err = newFrontMatter.AddTone(
		toneName,
		testTone,
	)
	if err == nil {
		t.Fatal(
			"expected to through an error if the tone name already exists",
		)
	}
	testCharacter := character.NewCharacter(
		nil,
		nil,
		&toneName,
	)
	testCharacterName := "remilia"
	err = newFrontMatter.AddCharacter(
		testCharacterName,
		testCharacter,
	)
	if err != nil {
		t.Fatal(err)
	}
	characterToneData, err := newFrontMatter.GetCharacterTone(
		testCharacterName,
	)
	if err != nil {
		t.Fatal(err)
	}
	isCharacterToneEqualsToTestTone := testTone.Equals(
		characterToneData,
	)
	if !isCharacterToneEqualsToTestTone {
		t.Fatal(
			"the character tone is not the same as the test tone",
		)
	}
}

// TestGetTone tests getting tone from identifier
func TestGetTone(t *testing.T) {
	t.Parallel()
}
