package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupRepo creates a bare "origin" and a working clone with one commit on
// main, cds the test into the clone, and returns the clone's path.
func setupRepo(t *testing.T) string {
	t.Helper()

	origin := filepath.Join(t.TempDir(), "origin.git")
	requireRun(t, "", "git", "init", "--bare", "-q", origin)

	work := filepath.Join(t.TempDir(), "work")
	requireRun(t, "", "git", "clone", "-q", origin, work)
	requireRun(t, work, "git", "-c", "user.email=test@example.com", "-c", "user.name=Test", "checkout", "-q", "-b", "main")
	require.NoError(t, os.WriteFile(filepath.Join(work, "README.md"), []byte("seed"), 0o644))
	requireRun(t, work, "git", "-c", "user.email=test@example.com", "-c", "user.name=Test", "add", "README.md")
	requireRun(t, work, "git", "-c", "user.email=test@example.com", "-c", "user.name=Test", "commit", "-q", "-m", "seed")
	requireRun(t, work, "git", "push", "-q", "-u", "origin", "main")

	t.Chdir(work)
	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")

	return work
}

func requireRun(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "%s %v: %s", name, args, out)
}

func TestStateBranchExists(t *testing.T) {
	setupRepo(t)

	exists, err := StateBranchExists("workflow/state")
	assert.NoError(t, err)
	assert.False(t, exists, "should not exist before EnsureStateBranch")

	require.NoError(t, EnsureStateBranch("workflow/state", "readme"))

	exists, err = StateBranchExists("workflow/state")
	assert.NoError(t, err)
	assert.True(t, exists, "should exist after EnsureStateBranch")
}

func TestEnsureStateBranchCreatesItAndReturns(t *testing.T) {
	setupRepo(t)

	err := EnsureStateBranch("workflow/state", "hello from readme")
	assert.NoError(t, err)

	branch, err := CurrentBranch()
	assert.NoError(t, err)
	assert.Equal(t, "main", branch, "should return to the original branch")

	requireRun(t, "", "git", "fetch", "-q", "origin")
	_, err = exec.Command("git", "rev-parse", "--verify", "origin/workflow/state").CombinedOutput()
	assert.NoError(t, err, "origin/workflow/state should exist")

	readme, err := exec.Command("git", "show", "origin/workflow/state:README.md").CombinedOutput()
	assert.NoError(t, err)
	assert.Contains(t, string(readme), "hello from readme")
}

func TestEnsureStateBranchIsIdempotent(t *testing.T) {
	setupRepo(t)

	require.NoError(t, EnsureStateBranch("workflow/state", "first"))
	require.NoError(t, EnsureStateBranch("workflow/state", "second"))

	branch, err := CurrentBranch()
	assert.NoError(t, err)
	assert.Equal(t, "main", branch)

	out, err := exec.Command("git", "rev-list", "--count", "origin/workflow/state").CombinedOutput()
	assert.NoError(t, err)
	assert.Equal(t, "1\n", string(out), "second call should not add another commit")

	readme, err := exec.Command("git", "show", "origin/workflow/state:README.md").CombinedOutput()
	assert.NoError(t, err)
	assert.Contains(t, string(readme), "first", "second call's readme content should not have been applied")
}
