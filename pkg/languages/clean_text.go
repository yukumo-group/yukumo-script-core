package languages

import (
	"github.com/dlclark/regexp2"
)

// CleanText cleans all the symbols in the text that is not japanese kana
func CleanText(
	rawText string,
) (string, error) {
	expression := `[^\p{Hiragana}\p{Katakana}\u30FC]+`
	re := regexp2.MustCompile(
		expression,
		0,
	)
	result, err := re.Replace(
		rawText,
		"",
		-1,
		-1,
	)
	return result, err
}
