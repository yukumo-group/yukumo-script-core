package config

import (
	"os"
	"testing"

	"github.com/yukumo-group/phontx/pkg/aqdata"
	"github.com/yukumo-group/phontx/pkg/custom"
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
	_, err = newFrontMatter.GetCharacter(
		"1145141919810",
	)
	if err == nil {
		t.Fatal(
			"expected to throw an error if there is no such character in front matter",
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

// TestGetToneAndSpeed tests getting tone and speed from identifier
func TestGetToneAndSpeed(t *testing.T) {
	t.Parallel()
	// Prepare tones, front matter and characters
	frontMatter := NewFrontMatter()
	tone1 := tone.NewData().SetAq10Preset(
		aqdata.Aq10F1,
	)
	tone2 := tone.NewData().SetAq10Preset(
		aqdata.Aq10Custom,
	).SetAq10CustomTone(
		custom.NewAq10CustomTone().WithAccent(
			114,
		).WithBase(
			custom.F1E,
		),
	)
	character1 := character.NewCharacter(
		nil,
		tone1,
		nil,
	)
	shallFailCharacter := character.NewCharacter(
		nil,
		nil,
		nil,
	)
	characterName := "remilia"
	shallFailCharacterName := "cirno"
	toneName := "tone2"
	characterFromToneName := "sakuya"
	var characterFromToneDefaultSpeed uint32 = 120
	characterFromTone := character.NewCharacter(
		&characterFromToneDefaultSpeed,
		nil,
		&toneName,
	)
	// Adds tones and characters to front matter
	err := frontMatter.AddCharacter(
		characterName,
		character1,
	)
	if err != nil {
		t.Fatal(err)
	}
	err = frontMatter.AddTone(
		toneName,
		tone2,
	)
	if err != nil {
		t.Fatal(err)
	}
	err = frontMatter.AddCharacter(
		shallFailCharacterName,
		shallFailCharacter,
	)
	if err != nil {
		t.Fatal(err)
	}
	err = frontMatter.AddCharacter(
		characterFromToneName,
		characterFromTone,
	)
	if err != nil {
		t.Fatal(err)
	}
	// Get tones
	toneForCharacter, err := frontMatter.GetToneByIdentifier(
		characterName,
	)
	if err != nil {
		t.Fatal(err)
	}
	isToneEquals := toneForCharacter.Equals(
		tone1,
	)
	if !isToneEquals {
		t.Fatal(
			"the tone fetched by character name does not have expected tone data",
		)
	}
	toneForTone2, err := frontMatter.GetToneByIdentifier(
		toneName,
	)
	if err != nil {
		t.Fatal(err)
	}
	isToneEqualsByTone := toneForTone2.Equals(
		tone2,
	)
	if !isToneEqualsByTone {
		t.Fatal(
			"the tone fetched by tone name does not have expected tone data",
		)
	}
	_, err = frontMatter.GetToneByIdentifier(
		shallFailCharacterName,
	)
	if err == nil {
		t.Fatal(
			"expected error to occur when getting character that do not have both tone and custom tone name",
		)
	}
	toneFetchedFromCharacterWithTone, err := frontMatter.GetToneByIdentifier(
		characterFromToneName,
	)
	if err != nil {
		t.Fatal(err)
	}
	isToneSameForToneFetchedFromCharacter := toneFetchedFromCharacterWithTone.Equals(
		tone2,
	)
	if !isToneSameForToneFetchedFromCharacter {
		t.Fatal(
			"failed to fetch the tone when the custom tone name is set for the character",
		)
	}
	// Test speed
	speedOfCharacterFromToneDefaultSpeed := frontMatter.GetSpeedByIdentifier(
		characterFromToneName,
	)
	if speedOfCharacterFromToneDefaultSpeed != characterFromToneDefaultSpeed {
		t.Fatalf(
			"expected character with name %s has default speed %d, got %d",
			characterFromToneName,
			speedOfCharacterFromToneDefaultSpeed,
			characterFromToneDefaultSpeed,
		)
	}
	var emptySpeed uint32 = 100
	speedForTone := frontMatter.GetSpeedByIdentifier(
		toneName,
	)
	if speedForTone != emptySpeed {
		t.Fatalf(
			"expected tone with name %s has speed %d, got %d",
			toneName,
			emptySpeed,
			speedForTone,
		)
	}
	speedForCharacter1 := frontMatter.GetSpeedByIdentifier(
		characterName,
	)
	if speedForCharacter1 != emptySpeed {
		t.Fatalf(
			"expected character with name %s has speed %d, got %d",
			characterName,
			emptySpeed,
			speedForCharacter1,
		)
	}
	frontMatter.WithDefaultSpeed(
		150,
	)
	emptySpeed = 150
	speedForTone = frontMatter.GetSpeedByIdentifier(
		toneName,
	)
	if speedForTone != emptySpeed {
		t.Fatalf(
			"expected tone with name %s has speed %d, got %d",
			toneName,
			emptySpeed,
			speedForTone,
		)
	}
	speedForCharacter1 = frontMatter.GetSpeedByIdentifier(
		characterName,
	)
	if speedForCharacter1 != emptySpeed {
		t.Fatalf(
			"expected character with name %s has speed %d, got %d",
			characterName,
			emptySpeed,
			speedForCharacter1,
		)
	}
	// Test the circumstance that there is no such character name or tone name
	_, err = frontMatter.GetToneByIdentifier(
		"114514",
	)
	if err == nil {
		t.Fatal(
			"expected to throw an error if there is no such character",
		)
	}
	speedForInvalidIdentifier := frontMatter.GetSpeedByIdentifier(
		"114514",
	)
	if speedForInvalidIdentifier != emptySpeed {
		t.Fatalf(
			"for invalid identifier, expected %d, got %d",
			emptySpeed,
			speedForInvalidIdentifier,
		)
	}
}
