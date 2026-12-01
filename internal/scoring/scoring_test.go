package scoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEmptyPassword(t *testing.T) {
	entropy, score := Estimate("", nil)

	assert.Zero(t, entropy)
	assert.Zero(t, score)
}
