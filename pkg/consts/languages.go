package consts

import (
	"fmt"
)

// Language defines the language to use
type Language int

const (
	// Japanese -> Use Japanese as the language for generation
	Japanese Language = iota
	// English -> Use English as the language for generation
	English
	// Chinese -> Use Chinese as the language for generation
	Chinese
)

// ToLanguage converts int to language
func ToLanguage(
	code int,
) (Language, error) {
	if code >= 0 && code < 3 {
		return Language(code), nil
	}
	return Japanese, fmt.Errorf(
		"language with code %d does not exists",
		code,
	)
}

// ToString converts language to string
func (lang Language) ToString() (string, error) {
	switch lang {
	case Japanese:
		return "Japanese", nil
	case English:
		return "English", nil
	case Chinese:
		return "Chinese", nil
	default:
		return "", fmt.Errorf(
			"language %d does not exists",
			lang,
		)
	}
}
