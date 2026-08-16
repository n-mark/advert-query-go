package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEncodeDecodeCursor(t *testing.T) {
	values := []interface{}{float64(1.23), "abc"}
	encoded := EncodeCursor(values)
	decoded, err := DecodeCursor(encoded)
	assert.NoError(t, err)
	assert.Len(t, decoded, 2)
}
