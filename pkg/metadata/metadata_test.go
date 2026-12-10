package metadata

import (
	"testing"

	"github.com/yukumo-group/yukumo-script-core/internal/testutils"
)

// TestMetadata tests functions of metadata
func TestMetadata(t *testing.T) {
	t.Parallel()
	metadataDict := map[string]any{
		"a": 1,
		"b": "abc",
	}
	testMetadata := NewMetadata()
	testMetadata.SafeBindMetadata(
		metadataDict,
	)
	metadataFetched := testMetadata.SafeGetMetadata()
	isMapsEqual := testutils.IsMapsEqual(
		metadataDict,
		metadataFetched,
	)
	if !isMapsEqual {
		t.Fatal(
			"the maps fetched after set is expected to be equal",
		)
	}
	testFieldName := "nothing"
	testFieldData := "114514"
	testMetadata.SafeSetMetadataOneField(
		testFieldName,
		testFieldData,
	)
	dataFetched := testMetadata.SafeGetMetadataOneField(
		testFieldName,
	)
	fetchedData, ok := dataFetched.(string)
	if !ok {
		t.Fatal(
			"the fetched data is not string",
		)
	}
	if fetchedData != testFieldData {
		t.Fatalf(
			"expected %s, got %s",
			testFieldData,
			fetchedData,
		)
	}
}
