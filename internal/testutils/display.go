package testutils

import (
	"github.com/1Vewton/structdisplay/pkg/display"
)

// DisplayStruct displays a data struct
func DisplayStruct(
	title string,
	data any,
) (string, error) {
	converter := display.NewConverter().WithRecursionLimit(
		99,
	)
	return converter.ConvertAnyData(
		title,
		"",
		data,
		0,
	)
}
