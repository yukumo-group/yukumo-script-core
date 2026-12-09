package testutils

import (
	"testing"
)

// TestChecksMapsEqual tests the checking for whether the maps are equal
func TestChecksMapsEqual(t *testing.T) {
	t.Parallel()
	mapA1 := map[string]any{
		"abc": 1,
		"cde": "cde",
	}
	mapB1 := map[string]any{
		"abc": 1,
		"cde": "cde",
	}
	maps1Equal := IsMapsEqual(
		mapA1,
		mapB1,
	)
	if !maps1Equal {
		t.Fatal(
			"two maps that expected to be equal is not equal",
		)
	}
	mapA2 := map[string]any{
		"abc": 3,
		"cde": "cde",
	}
	mapB2 := map[string]any{
		"abc": 1,
		"cde": "aavc",
	}
	maps2Equal := IsMapsEqual(
		mapA2,
		mapB2,
	)
	if maps2Equal {
		t.Fatal(
			"two maps that expected to be unequal is equal",
		)
	}
}
