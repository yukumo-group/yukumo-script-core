package languages

import (
	"fmt"

	kanatrans "github.com/Luigi-Pizzolito/English2KanaTransliteration"
	"github.com/yukumo-group/Chinese2KanaConverter/pkg/converter"
	"github.com/yukumo-group/yukumo-script-core/pkg/consts"
	"github.com/yukumo-group/yukumo-script-core/pkg/languages/numbers"
)

// FromAllToKana converts normal japanese or english words to kana
func FromAllToKana(
	text string,
) (string, error) {
	converter := kanatrans.NewAllToKana()
	convertedText := converter.Convert(
		text,
	)
	return convertedText, nil
}

// FromChineseToKana converts normal Chinese or english words to kana
func FromChineseToKana(
	text string,
	useChineseHeteronym bool,
) (string, error) {
	return converter.SingleChinesePieceToKana(
		text,
		useChineseHeteronym,
	)
}

// Converter defines the converter for converting
type Converter struct {
	UseChineseHeteronym bool
}

// NewConverter creates new converter
func NewConverter(
	useChineseHeteronym bool,
) *Converter {
	return &Converter{
		UseChineseHeteronym: useChineseHeteronym,
	}
}

// Convert converts languages to Japanese kana without any symbols
func (converter *Converter) Convert(
	languageType consts.Language,
	text string,
) (string, error) {
	textCleaned, err := numbers.ConvertNumbersByLang(
		text,
		languageType,
	)
	if err != nil {
		return "", err
	}
	switch languageType {
	case consts.Chinese:
		result, err := FromChineseToKana(
			textCleaned,
			converter.UseChineseHeteronym,
		)
		if err != nil {
			return "", err
		}
		return CleanText(
			result,
		)
	case consts.Japanese:
		result, err := FromAllToKana(
			textCleaned,
		)
		if err != nil {
			return "", err
		}
		return CleanText(
			result,
		)
	case consts.English:
		result, err := FromAllToKana(
			textCleaned,
		)
		if err != nil {
			return "", err
		}
		return CleanText(
			result,
		)
	default:
		languageName, err := languageType.ToString()
		if err != nil {
			return "", err
		}
		return "", fmt.Errorf(
			"language %s is not supported",
			languageName,
		)
	}
}
