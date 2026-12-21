package numbers

import (
	"fmt"
	"strconv"
	"strings"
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
		result = strings.Replace(
			result,
			numberString,
			numberRep,
			-1,
		)
	}
	return result, nil
}
