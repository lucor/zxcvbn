package frequency

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadLists(t *testing.T) {
	lists, err := LoadLists()
	assert.NoError(t, err)
	assert.Len(t, lists, 5)
	for _, name := range []string{"MaleNames", "FemaleNames", "Surname", "English", "Passwords"} {
		list, ok := lists[name]
		assert.True(t, ok, "missing list %q", name)
		assert.Equal(t, name, list.Name)
		assert.NotEmpty(t, list.List)
	}
}
