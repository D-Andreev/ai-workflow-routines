package bootstrap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteProjectFilesCreatesBoth(t *testing.T) {
	root := t.TempDir()

	require.NoError(t, WriteProjectFiles(root))

	gotchas, err := os.ReadFile(filepath.Join(root, "workflow", "learnings", "gotchas.md"))
	require.NoError(t, err)
	assert.Equal(t, GotchasMD, string(gotchas))

	project, err := os.ReadFile(filepath.Join(root, "workflow", "PROJECT.md"))
	require.NoError(t, err)
	assert.Equal(t, ProjectMD, string(project))
}

func TestMissingProjectFiles(t *testing.T) {
	root := t.TempDir()

	missing := MissingProjectFiles(root)
	assert.ElementsMatch(t, []string{
		filepath.Join("workflow", "PROJECT.md"),
		filepath.Join("workflow", "learnings", "gotchas.md"),
	}, missing)

	require.NoError(t, WriteProjectFiles(root))

	assert.Empty(t, MissingProjectFiles(root))
}

func TestWriteProjectFilesDoesNotOverwriteExisting(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, WriteProjectFiles(root))

	projectPath := filepath.Join(root, "workflow", "PROJECT.md")
	require.NoError(t, os.WriteFile(projectPath, []byte("custom project content"), 0o644))

	require.NoError(t, WriteProjectFiles(root))

	got, err := os.ReadFile(projectPath)
	require.NoError(t, err)
	assert.Equal(t, "custom project content", string(got), "re-running init should not clobber existing PROJECT.md")
}
