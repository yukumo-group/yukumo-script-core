package character

import (
	"os"
	"testing"

	"github.com/yukumo-group/phontx/pkg/aqdata"
	"github.com/yukumo-group/phontx/pkg/tone"
	"github.com/yukumo-group/yukumo-script-core/internal/testutils"
)

// TestDataLoading tests the binary data loading of character data
func TestDataLoading(t *testing.T) {
	t.Parallel()
	const testDataFilePath string = "testdata/testdata.yaml"
	const testDataFilePath2 string = "testdata/testdata2.yaml"
	// Tests loading from yaml
	t.Run(
		"TestLoadFromYAML",
		func(t *testing.T) {
			fileData, err := os.ReadFile(
				testDataFilePath,
			)
			if err != nil {
				t.Fatal(err)
			}
			reloadedData, err := RawCharacterFromYAML(
				fileData,
			)
			if err != nil {
				t.Fatal(err)
			}
			convertedData, err := reloadedData.Convert()
			if err != nil {
				t.Fatal(err)
			}
			if convertedData.DefaultSpeed == nil {
				t.Fatal(
					"expected the default speed not to be nil",
				)
			}
			if *convertedData.DefaultSpeed != 100 {
				t.Fatalf(
					"expected %d, got %d for default speed",
					*convertedData.DefaultSpeed,
					100,
				)
			}
			isTonesSame := aqdata.IsPresetsEqual(
				convertedData.GetTone().Aq1Preset,
				&aqdata.Aq1F1,
			)
			if !isTonesSame {
				t.Fatalf(
					"expected %s, got %s",
					convertedData.GetTone().Aq1Preset.ToString(),
					aqdata.Aq1F1.ToString(),
				)
			}
		},
	)
	// Tests data loading from yaml with empty default speed
	t.Run(
		"TestLoadFromYAMLWithEmptyDefaultSpeed",
		func(t *testing.T) {
			data, err := os.ReadFile(
				testDataFilePath2,
			)
			if err != nil {
				t.Fatal(err)
			}
			converted, err := RawCharacterFromYAML(
				data,
			)
			if err != nil {
				t.Fatal(err)
			}
			if converted.DefaultSpeed != nil {
				t.Fatal(
					"expected the default speed to be nil",
				)
			}
		},
	)
}

// TestMetadata tests functions related to metadata
func TestMetadata(t *testing.T) {
	t.Parallel()
	characterTone := tone.NewData()
	newCharacter := NewCharacter(
		nil,
		characterTone,
		nil,
	)
	metaData := map[string]any{
		"abc": 114514,
	}
	newCharacter.BindMetadata(
		metaData,
	)
	metaDataFetchedAgain := newCharacter.GetMetadata()
	isMetaDatasEqual := testutils.IsMapsEqual(
		metaData,
		metaDataFetchedAgain,
	)
	if !isMetaDatasEqual {
		t.Fatal(
			"the metadatas fetched and the original is not the same",
		)
	}
}

// TestDataLoadingWithMetadata tests data loading with metadata
func TestDataLoadingWithMetadata(t *testing.T) {
	t.Parallel()
	expectedMetadata := map[string]any{
		"profile_image": "./711.jpg",
	}
	const testDataPath string = "./testdata/testdata3.yaml"
	byteData, err := os.ReadFile(
		testDataPath,
	)
	if err != nil {
		t.Fatal(err)
	}
	dataFetched, err := RawCharacterFromYAML(
		byteData,
	)
	if err != nil {
		t.Fatal(err)
	}
	convertedData, err := dataFetched.Convert()
	if err != nil {
		t.Fatal(err)
	}
	metadataFetched := convertedData.SafeGetMetadata()
	if metadataFetched == nil {
		t.Fatal(
			"the metadata fetched is nil",
		)
	}
	isMetadatasEqual := testutils.IsMapsEqual(
		metadataFetched,
		expectedMetadata,
	)
	if !isMetadatasEqual {
		t.Fatal(
			"the datas are not equal before and after fetching",
		)
	}
}
