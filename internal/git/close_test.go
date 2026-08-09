package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiffNameOnlyAndCommitsSince(t *testing.T) {
	work := setupRepo(t)

	fromOut, err := exec.Command("git", "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	from := strings.TrimSpace(string(fromOut))

	require.NoError(t, os.WriteFile(filepath.Join(work, "a.txt"), []byte("a"), 0o644))
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "add", "a.txt")
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "commit", "-q", "-m", "add a")

	require.NoError(t, os.WriteFile(filepath.Join(work, "b.txt"), []byte("b"), 0o644))
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "add", "b.txt")
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "commit", "-q", "-m", "add b")

	toOut, err := exec.Command("git", "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	to := strings.TrimSpace(string(toOut))

	paths, err := DiffNameOnly(from, to)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"a.txt", "b.txt"}, paths)

	count, err := CommitsSince(from, to)
	require.NoError(t, err)
	assert.Equal(t, 2, count)
}

func TestFetchCommitsBySHA(t *testing.T) {
	work := setupRepo(t)

	require.NoError(t, os.WriteFile(filepath.Join(work, "a.txt"), []byte("a"), 0o644))
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "add", "a.txt")
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "commit", "-q", "-m", "add a")
	shaOut, err := exec.Command("git", "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	sha := strings.TrimSpace(string(shaOut))
	requireRun(t, work, "git", "push", "-q", "origin", "main")

	require.NoError(t, FetchCommits(sha))
	out, err := exec.Command("git", "cat-file", "-t", sha).Output()
	require.NoError(t, err)
	assert.Equal(t, "commit", strings.TrimSpace(string(out)))
}
