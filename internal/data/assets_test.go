package data

import (
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEmbeddedAssets(t *testing.T) {
	names, err := fs.Glob(Assets, "data/*.json")
	assert.NoError(t, err)
	assert.Len(t, names, 10)

	for _, name := range names {
		content, err := fs.ReadFile(Assets, name)
		assert.NoError(t, err)
		assert.NotEmpty(t, content)
	}
}
