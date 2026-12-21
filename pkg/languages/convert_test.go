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
	const expectedData1 string = "ヘローゼアー"
	const expectedData2 string = "ヘローコンニチハヘローミキショウゲン"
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

// TestConvertionUsesChinese tests convertion that uses Chinese
func TestChineseConvertion(t *testing.T) {
	t.Parallel()
	err := InitializeChineseConverter()
	if err != nil {
		t.Fatal(err)
	}
	t.Run(
		" TestChineseConvertion",
		func(*testing.T) {
			const testdata1 string = "你好"
			const expecteddata1 string = "ニーハオ"
			converter := NewConverter(
				false,
			)
			convertedData, err := converter.Convert(
				consts.Chinese,
				testdata1,
			)
			if err != nil {
				t.Fatal(err)
			}
			if convertedData != expecteddata1 {
				t.Fatalf(
					"expected %s, got %s",
					expecteddata1,
					convertedData,
				)
			}
			const testdata2 string = "你好，你好！！！！"
			const expecteddata2 string = "ニーハオニーハオ"
			convertedData2, err := converter.Convert(
				consts.Chinese,
				testdata2,
			)
			if err != nil {
				t.Fatal(err)
			}
			if convertedData2 != expecteddata2 {
				t.Fatalf(
					"expected %s, got %s",
					expecteddata2,
					convertedData2,
				)
			}
		},
	)
	t.Run(
		"TestNumbersConvertion",
		func(*testing.T) {
			converter := NewConverter(
				false,
			)
			// Chinese
			const testdata1Numbers string = "114514"
			const testdata1Text string = "一一四五一四"
			convertedData1, err := converter.Convert(
				consts.Chinese,
				testdata1Numbers,
			)
			if err != nil {
				t.Fatal(err)
			}
			convertedData2, err := converter.Convert(
				consts.Chinese,
				testdata1Text,
			)
			if err != nil {
				t.Fatal(err)
			}
			if convertedData1 != convertedData2 {
				t.Fatalf(
					"expected %s, got %s",
					convertedData1,
					convertedData2,
				)
			}
			// English
			const testdata2Numbers string = "114514"
			const testdata2Text string = "one one four five one four"
			convertedData3, err := converter.Convert(
				consts.English,
				testdata2Numbers,
			)
			if err != nil {
				t.Fatal(err)
			}
			convertedData4, err := converter.Convert(
				consts.English,
				testdata2Text,
			)
			if err != nil {
				t.Fatal(err)
			}
			if convertedData3 != convertedData4 {
				t.Fatalf(
					"expected %s, got %s",
					convertedData3,
					convertedData4,
				)
			}
			// Japanese
			const testdata3Numbers string = "114514"
			const testdata3Text string = "いち いち よ ご いち よ"
			convertedData5, err := converter.Convert(
				consts.Japanese,
				testdata3Numbers,
			)
			if err != nil {
				t.Fatal(err)
			}
			convertedData6, err := converter.Convert(
				consts.Japanese,
				testdata3Text,
			)
			if err != nil {
				t.Fatal(err)
			}
			if convertedData5 != convertedData6 {
				t.Fatalf(
					"expected %s, got %s",
					convertedData5,
					convertedData6,
				)
			}
		},
	)
}
