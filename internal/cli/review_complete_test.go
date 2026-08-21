package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupReviewCompleteRepo(t *testing.T, issue int, stateJSON string) string {
	t.Helper()

	origin := filepath.Join(t.TempDir(), "origin.git")
	requireReviewRun(t, "", "git", "init", "--bare", "-q", origin)

	work := filepath.Join(t.TempDir(), "work")
	requireReviewRun(t, "", "git", "clone", "-q", origin, work)

	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")

	requireReviewRun(t, work, "git", "checkout", "-q", "-b", "workflow/state")
	dir := issueDir(issue)
	require.NoError(t, os.MkdirAll(filepath.Join(work, dir), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(work, dir, "state.json"), []byte(stateJSON), 0o644))
	requireReviewRun(t, work, "git", "add", dir)
	requireReviewRun(t, work, "git", "commit", "-q", "-m", "seed state")
	requireReviewRun(t, work, "git", "push", "-q", "-u", "origin", "workflow/state")

	t.Chdir(work)
	return dir
}

func requireReviewRun(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "%s %v: %s", name, args, out)
}

func TestRunReviewCompleteErrorsWhenPRNotRecordedInState(t *testing.T) {
	setupReviewCompleteRepo(t, 42, `{
		"id": "issue-42",
		"issue_number": 42,
		"phase": "review",
		"work_branch": "workflow/issue-42",
		"artifacts": {}
	}`)

	err := runReviewComplete(&cobra.Command{}, ReviewCompleteArgs{
		Issue:   42,
		Verdict: "APPROVE",
		Summary: "Looks good.",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pr_number/pr_url are not set in state.json")
}
