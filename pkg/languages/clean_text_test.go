package languages

import (
	"testing"
)

// TestCleanText tests the text cleaning
func TestCleanText(t *testing.T) {
	t.Parallel()
	const cleanKanaText string = "ソファー"
	const kanaText1 string = "ソファー1112334"
	cleanedText, err := CleanText(kanaText1)
	if err != nil {
		t.Fatal(err)
	}
	if cleanKanaText != cleanedText {
		t.Fatalf(
			"expected %s, got %s",
			cleanKanaText,
			cleanedText,
		)
	}
}
