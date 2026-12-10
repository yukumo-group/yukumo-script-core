package metadata

import (
	"maps"
	"sync"
)

// StructWithMetadata defines base for data struct with metadata
type StructWithMetadata struct {
	lock     sync.RWMutex
	Metadata map[string]any
}

// NewMetadata creates new metadata struct
func NewMetadata() *StructWithMetadata {
	return &StructWithMetadata{
		Metadata: map[string]any{},
	}
}

// BindMetadata binds metadata to the struct
func (data *StructWithMetadata) BindMetadata(
	metadata map[string]any,
) {
	bindedMetadata := maps.Clone(
		metadata,
	)
	data.Metadata = bindedMetadata
}

// SetMetadataOneField sets one field of metadata to the struct
func (data *StructWithMetadata) SetMetadataOneField(
	fieldName string,
	value any,
) {
	if data.Metadata == nil {
		data.Metadata = map[string]any{}
	}
	data.Metadata[fieldName] = value
}

// GetMetadata gets metadata
func (data *StructWithMetadata) GetMetadata() map[string]any {
	if data.Metadata == nil {
		data.Metadata = map[string]any{}
	}
	return maps.Clone(
		data.Metadata,
	)
}

// GetMetadataOneField gets metadata for one field
//
// Returns nil if no such field exists
func (data *StructWithMetadata) GetMetadataOneField(
	fieldName string,
) any {
	if data.Metadata == nil {
		return nil
	}
	result, exists := data.Metadata[fieldName]
	if !exists {
		return nil
	}
	return result
}

// SafeGetMetadata gets metadata safely
func (data *StructWithMetadata) SafeGetMetadata() map[string]any {
	data.lock.RLock()
	defer data.lock.RUnlock()
	result := data.GetMetadata()
	return result
}

// SafeBindMetadata binds the metadata safely
func (data *StructWithMetadata) SafeBindMetadata(
	metadata map[string]any,
) {
	data.lock.Lock()
	defer data.lock.Unlock()
	data.BindMetadata(
		metadata,
	)
}

// SafeSetMetadataOneField sets one metadata safely for only one field
func (data *StructWithMetadata) SafeSetMetadataOneField(
	fieldName string,
	value any,
) {
	data.lock.Lock()
	defer data.lock.Unlock()
	data.SetMetadataOneField(
		fieldName,
		value,
	)
}

// SafeGetMetadataOneField gets value for one field
func (data *StructWithMetadata) SafeGetMetadataOneField(
	fieldName string,
) any {
	data.lock.RLock()
	defer data.lock.RUnlock()
	result := data.GetMetadataOneField(
		fieldName,
	)
	return result
}
