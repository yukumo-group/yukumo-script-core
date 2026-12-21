package numbers

import (
	"testing"

	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
)

// TestConvertNumbers tests converting numbers to texts
func TestConvertNumbers(t *testing.T) {
	t.Parallel()
	const testdataChinese string = "114514号"
	const resultChinese string = "一 一 四 五 一 四 号"
	convertedChineseData, err := ReplaceNumbers(
		testdataChinese,
		chineseNumbersMap,
	)
	if err != nil {
		t.Fatal(err)
	}
	if convertedChineseData != resultChinese {
		t.Fatalf(
			"expected %s, got %s",
			resultChinese,
			convertedChineseData,
		)
	}
}

// TestConvertByConst tests converting by providing language const
func TestConvertByConst(t *testing.T) {
	t.Parallel()
	const testdataChinese string = "114514号"
	const expectedChinese string = "一 一 四 五 一 四 号"
	convertedChinese, err := ConvertNumbersByLang(
		testdataChinese,
		consts.Chinese,
	)
	if err != nil {
		t.Fatal(err)
	}
	if convertedChinese != expectedChinese {
		t.Fatalf(
			"expected %s, got %s",
			expectedChinese,
			convertedChinese,
		)
	}
	const testdataEnglish string = "No. 114514"
	const expectedEnglish string = "No. one one four five one four "
	convertedEnglish, err := ConvertNumbersByLang(
		testdataEnglish,
		consts.English,
	)
	if err != nil {
		t.Fatal(err)
	}
	if convertedEnglish != expectedEnglish {
		t.Fatalf(
			"expected %s, got %s",
			expectedEnglish,
			convertedEnglish,
		)
	}
	const testdataJapanese string = "No. 114514"
	const expectedJapanese string = "No. いち いち よ ご いち よ "
	convertedJapanese, err := ConvertNumbersByLang(
		testdataJapanese,
		consts.Japanese,
	)
	if err != nil {
		t.Fatal(err)
	}
	if convertedJapanese != expectedJapanese {
		t.Fatalf(
			"expected %s, got %s",
			expectedJapanese,
			convertedJapanese,
		)
	}
}
