package msb

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMissingSnapshot(t *testing.T) {
	assert.True(t, missingSnapshot(errors.New(
		"msb snapshot: error: io error: No such file or directory (os error 2)")))
	assert.False(t, missingSnapshot(errors.New("msb snapshot: error: surviving checkpoint")))
}
