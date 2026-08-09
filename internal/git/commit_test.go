package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckoutStateBranchAndCommitAndPush(t *testing.T) {
	work := setupRepo(t)
	require.NoError(t, EnsureStateBranch("workflow/state", "readme"))

	require.NoError(t, CheckoutStateBranch("workflow/state"))
	branch, err := CurrentBranch()
	require.NoError(t, err)
	assert.Equal(t, "workflow/state", branch)

	require.NoError(t, os.MkdirAll(filepath.Join(work, "issues", "42"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(work, "issues", "42", "state.json"), []byte("{}"), 0o644))

	require.NoError(t, CommitAndPush("workflow/state", "workflow(issue-42): clarify — init handoff", []string{"issues/42"}))

	out, err := exec.Command("git", "rev-list", "--count", "workflow/state").CombinedOutput()
	require.NoError(t, err)
	assert.Equal(t, "2\n", string(out), "should be init commit + this commit")

	requireRun(t, "", "git", "fetch", "-q", "origin")
	remoteFile, err := exec.Command("git", "show", "origin/workflow/state:issues/42/state.json").CombinedOutput()
	require.NoError(t, err)
	assert.Equal(t, "{}", string(remoteFile))
}
