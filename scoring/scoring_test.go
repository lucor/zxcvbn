package scoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEmptyPasswordHasNilMatchSequence(t *testing.T) {
	result := MinimumEntropyMatchSequence("", nil)

	assert.Nil(t, result.MatchSequence)
}
