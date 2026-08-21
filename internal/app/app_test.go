package app_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goropikari/rbcomment/internal/app"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunDiff(t *testing.T) {
	t.Run("when a Ruby comment changes in Git: emits only the changed comment", func(t *testing.T) {
		// Arrange
		dir := t.TempDir()
		require.NoError(t, runGit(dir, "init"))
		require.NoError(t, runGit(dir, "config", "user.email", "test@example.com"))
		require.NoError(t, runGit(dir, "config", "user.name", "Test User"))
		path := filepath.Join(dir, "sample.rb")
		require.NoError(t, os.WriteFile(path, []byte("# unchanged\nclass Sample\nend\n"), 0o600))
		require.NoError(t, runGit(dir, "add", "sample.rb"))
		require.NoError(t, runGit(dir, "commit", "-m", "initial"))
		require.NoError(t, os.WriteFile(path, []byte("# changed\nclass Sample\nend\n"), 0o600))

		t.Chdir(dir)

		var stdout, stderr bytes.Buffer

		// Act
		status := app.Run([]string{"diff"}, strings.NewReader(""), &stdout, &stderr)

		// Assert
		require.Equal(t, 0, status)
		assert.Contains(t, stdout.String(), `"comment":"changed"`)
		assert.NotContains(t, stdout.String(), `"comment":"unchanged"`)
		assert.Empty(t, stderr.String())
	})
}

func TestRunHelp(t *testing.T) {
	t.Run("when the root command requests help: lists the diff subcommand", func(t *testing.T) {
		// Arrange
		var stdout, stderr bytes.Buffer

		// Act
		status := app.Run([]string{"--help"}, strings.NewReader(""), &stdout, &stderr)

		// Assert
		require.Equal(t, 0, status)
		assert.Contains(t, stderr.String(), "diff")
		assert.Contains(t, stderr.String(), "JSON Lines")
		assert.Contains(t, stderr.String(), "rbcomment.yaml")
		assert.Contains(t, stderr.String(), "--mode tagged")
	})

	t.Run("when the diff command requests help: lists its extraction flags", func(t *testing.T) {
		// Arrange
		var stdout, stderr bytes.Buffer

		// Act
		status := app.Run([]string{"diff", "--help"}, strings.NewReader(""), &stdout, &stderr)

		// Assert
		require.Equal(t, 0, status)
		assert.Contains(t, stderr.String(), "context-lines")
		assert.Contains(t, stderr.String(), "HEAD")
		assert.Contains(t, stderr.String(), "-- app/models/user.rb")
	})
}

func runGit(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir

	return cmd.Run()
}
