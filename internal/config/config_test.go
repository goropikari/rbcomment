package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/goropikari/rbcomment/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscover(t *testing.T) {
	t.Run("when the project has rbcomment configuration: loads the rbcomment file", func(t *testing.T) {
		// Arrange
		dir := t.TempDir()
		t.Chdir(dir)
		path := filepath.Join(dir, ".rbcomment.yaml")
		require.NoError(t, os.WriteFile(path, []byte("mode: tagged\ntags: [TODO]\n"), 0o600))

		// Act
		got, err := config.Discover("")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, "tagged", got.Mode)
		assert.Equal(t, []string{"TODO"}, got.Tags)
	})
}
