package bts

// BytesSame checks whether the bytes are the same
func BytesSame(
	a []byte,
	b []byte,
) bool {
	if len(a) != len(b) {
		return false
	}
	for i, pos := range a {
		if i >= len(b) {
			return false
		}
		if pos != b[i] {
			return false
		}
	}
	return true
}
