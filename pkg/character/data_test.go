package character

import (
	"os"
	"testing"

	"github.com/yukumo-group/phontx/pkg/aqdata"
)

// TestDataLoading tests the binary data loading of character data
func TestDataLoading(t *testing.T) {
	t.Parallel()
	const testDataFilePath string = "testdata/testdata.yaml"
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
		convertedData.Tone.Aq1Preset,
		&aqdata.Aq1F1,
	)
	if !isTonesSame {
		t.Fatalf(
			"expected %s, got %s",
			convertedData.Tone.Aq1Preset.ToString(),
			aqdata.Aq1F1.ToString(),
		)
	}
}
