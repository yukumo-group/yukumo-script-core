package languages

import (
	"testing"

	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
)

// TestJapaneseAndEnglishConvertion tests the converting of English and Japanese text
func TestJapaneseAndEnglishConvertion(t *testing.T) {
	t.Parallel()
	const testData1 string = "Hello there."
	const testData2 string = "Hello! こんにちは~ ヘロー, miki松原。"
	const expectedData1 string = "ヘロー　ゼアー。"
	const expectedData2 string = "ヘロー！　コンニチハ〜　ヘロー、　ミキショウゲン。"
	testConverter := NewConverter(
		false,
	)
	result1, err := testConverter.Convert(
		consts.English,
		testData1,
	)
	if err != nil {
		t.Fatal(err)
	}
	if result1 != expectedData1 {
		t.Fatalf(
			"expected %s, got %s",
			expectedData1,
			result1,
		)
	}
	result2, err := testConverter.Convert(
		consts.English,
		testData2,
	)
	if err != nil {
		t.Fatal(err)
	}
	if result2 != expectedData2 {
		t.Fatalf(
			"expected %s, got %s",
			expectedData2,
			result2,
		)
	}
}
