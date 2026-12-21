package numbers

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
)

// ReplaceNumbers defines the number to replace
func ReplaceNumbers(
	originalString string,
	numbersMap map[int]string,
) (string, error) {
	result := originalString
	for i := 0; i < 10; i++ {
		numberRep, exists := numbersMap[i]
		if !exists {
			return "", fmt.Errorf(
				"the representation for number %d does not exist",
				i,
			)
		}
		numberString := strconv.Itoa(
			i,
		)
		numberRep += " "
		result = strings.ReplaceAll(
			result,
			numberString,
			numberRep,
		)
	}
	return result, nil
}

// ConvertNumbersByLang converts numbers by providing pre-defined language
func ConvertNumbersByLang(
	originalText string,
	lang consts.Language,
) (string, error) {
	switch lang {
	case consts.Chinese:
		return ReplaceNumbers(
			originalText,
			chineseNumbersMap,
		)
	case consts.English:
		return ReplaceNumbers(
			originalText,
			englishNumbersMap,
		)
	case consts.Japanese:
		return ReplaceNumbers(
			originalText,
			japaneseNumbersMap,
		)
	default:
		return "", fmt.Errorf(
			"language with index %d is not supported",
			lang,
		)
	}
}
