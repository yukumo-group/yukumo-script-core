package numbers

import (
	"testing"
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
