package data

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAsset(t *testing.T) {
	content, err := Asset("data/Passwords.json")

	assert.NoError(t, err)
	assert.NotEmpty(t, content)

	_, err = Asset("data/Missing.json")
	assert.Error(t, err)
}

func TestAssetNames(t *testing.T) {
	names := AssetNames()

	assert.Len(t, names, 10)
	assert.Contains(t, names, "data/Passwords.json")
	assert.Contains(t, names, "data/Qwerty.json")
}

func TestAssetInfoMode(t *testing.T) {
	info, err := AssetInfo("data/Passwords.json")

	assert.NoError(t, err)
	assert.Equal(t, os.FileMode(0o644), info.Mode().Perm())
}

func TestRestoreAsset(t *testing.T) {
	dir := t.TempDir()

	err := RestoreAsset(dir, "data/Passwords.json")
	assert.NoError(t, err)

	restored, err := os.ReadFile(filepath.Join(dir, "data", "Passwords.json"))
	assert.NoError(t, err)

	original, err := Asset("data/Passwords.json")
	assert.NoError(t, err)
	assert.Equal(t, original, restored)
}
