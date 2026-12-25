package domain

import (
	"bytes"
	"os"
	"testing"

	"github.com/asticode/go-astisub"
	"github.com/yukumo-group/yukumo-script-core/internal/bts"
	"github.com/yukumo-group/yukumo-script-core/internal/ids"
)

// TestStatusSetting tests the setting for status
func TestStatusSetting(t *testing.T) {
	t.Parallel()
	const testdataPath string = "./testdata/114514.wav"
	const testSubtitlePath string = "./testdata/example-in-breaklines.ttml"
	id := ids.GenerateGenerationTaskID()
	newData := NewGenerationTaskStatus(
		id,
	)
	fetchedStatus := newData.GetAudioGenerationStatus()
	if fetchedStatus == nil {
		t.Fatal(
			"expected not to get a nil status",
		)
	}
	if *fetchedStatus != Added {
		t.Fatalf(
			"expected current status to be %d, got %d",
			Added,
			*fetchedStatus,
		)
	}
	newData.StartGeneration()
	fetchedStatusAfterGeneration := newData.GetAudioGenerationStatus()
	if fetchedStatusAfterGeneration == nil {
		t.Fatal(
			"expected not to get a nil status",
		)
	}
	if *fetchedStatusAfterGeneration != Generating {
		t.Fatalf(
			"expected current status to be %d, got %d",
			Generating,
			*fetchedStatusAfterGeneration,
		)
	}
	testDataBytes, err := os.ReadFile(
		testdataPath,
	)
	if err != nil {
		t.Fatal(err)
	}
	newData.FinishAudioGeneration(
		testDataBytes,
	)
	testSubtitleBytes, err := os.ReadFile(
		testSubtitlePath,
	)
	if err != nil {
		t.Fatal(err)
	}
	subtitleData, err := astisub.ReadFromTTML(
		bytes.NewBuffer(
			testSubtitleBytes,
		),
	)
	if err != nil {
		t.Fatal(err)
	}
	newData.FinishSubtitleGeneration(
		subtitleData,
	)
	audioGenerationStatus := newData.GetAudioGenerationStatus()
	if audioGenerationStatus == nil {
		t.Fatal(
			"the audio generation status cannot be empty",
		)
	}
	if *audioGenerationStatus != Succeed {
		t.Fatalf(
			"expected the generation status to be %d, got %d",
			Succeed,
			*audioGenerationStatus,
		)
	}
	subtitleGenerationStatus := newData.GetSubtitleGenerationStatus()
	if subtitleGenerationStatus == nil {
		t.Fatal(
			"the subtitle generation status cannot be empty",
		)
	}
	if *subtitleGenerationStatus != Succeed {
		t.Fatalf(
			"expected the generation status to be %d, got %d",
			Succeed,
			*subtitleGenerationStatus,
		)
	}
	audioResult, err := newData.GetAudioGenerationResult()
	if err != nil {
		t.Fatal(err)
	}
	isFetchedResultSame := bts.BytesSame(
		audioResult,
		testDataBytes,
	)
	if !isFetchedResultSame {
		t.Fatal(
			"the fetched result is not the same as the data read from test file",
		)
	}
	fetchedResult, err := newData.GetSubtitleGenerationResult(
		TTML,
	)
	if err != nil {
		t.Fatal(err)
	}
	fechedSubtitle, err := astisub.ReadFromTTML(
		bytes.NewBuffer(
			fetchedResult,
		),
	)
	if err != nil {
		t.Fatal(err)
	}
	dur1 := subtitleData.Duration()
	dur2 := fechedSubtitle.Duration()
	if dur1 != dur2 {
		t.Fatalf(
			"the datas are not the same, as the duration for original data is %d, after is %d",
			dur1.Microseconds(),
			dur2.Microseconds(),
		)
	}
}
