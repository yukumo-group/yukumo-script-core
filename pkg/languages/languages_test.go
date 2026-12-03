package languages

import (
	"testing"
)

// TestToLanguage tests converting code to language
func TestToLanguage(t *testing.T) {
	t.Parallel()
	// 0
	language0, err := ToLanguage(0)
	if err != nil {
		t.Fatal(err)
	}
	if language0 != Japanese {
		t.Fatalf(
			"expected %d, got %d",
			Japanese,
			language0,
		)
	}
	// 5
	_, err = ToLanguage(5)
	if err == nil {
		t.Fatal(
			"expected the convertion to fail",
		)
	}
	// -1
	_, err = ToLanguage(-1)
	if err == nil {
		t.Fatal(
			"expected the convertion to fail",
		)
	}
}
