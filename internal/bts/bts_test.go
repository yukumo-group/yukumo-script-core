package bts

import (
	"os"
	"testing"
)

// TestBytesSame tests whether the bytes data are the same
func TestBytesSame(t *testing.T) {
	t.Parallel()
	const testdata1Path string = "./testdata/114514.wav"
	const testdata2Path string = "./testdata/example-in-breaklines.ttml"
	testData1, err := os.ReadFile(
		testdata1Path,
	)
	if err != nil {
		t.Fatal(err)
	}
	result1 := BytesSame(
		testData1,
		testData1,
	)
	if !result1 {
		t.Fatal(
			"expected to get true if two datas are the same",
		)
	}
	testData2, err := os.ReadFile(
		testdata2Path,
	)
	if err != nil {
		t.Fatal(err)
	}
	result2 := BytesSame(
		testData1,
		testData2,
	)
	if result2 {
		t.Fatal(
			"expected two datas to be different",
		)
	}
}
