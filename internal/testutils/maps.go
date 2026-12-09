package testutils

// IsMapsEqual checks if the maps are equal
func IsMapsEqual(
	a map[string]any,
	b map[string]any,
) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		valueInb, exists := b[key]
		if !exists {
			return false
		}
		if valueInb != value {
			return false
		}
	}
	return true
}
