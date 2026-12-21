package languages

import (
	"github.com/yukumo-group/Chinese2KanaConverter/pkg/converter"
)

// InitializeChineseConverter initializes the converter
func InitializeChineseConverter() error {
	return converter.InitEmbedGSEDict(
		"zh",
	)
}
