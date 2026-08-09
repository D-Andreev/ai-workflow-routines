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

func TestEnsureWorkBranchCreatesAndChecksOut(t *testing.T) {
	setupRepo(t)

	created, err := EnsureWorkBranch("workflow/issue-42", "main")
	require.NoError(t, err)
	assert.True(t, created)

	branch, err := CurrentBranch()
	require.NoError(t, err)
	assert.Equal(t, "workflow/issue-42", branch, "should leave the work branch checked out")

	requireRun(t, "", "git", "fetch", "-q", "origin")
	_, err = exec.Command("git", "rev-parse", "--verify", "origin/workflow/issue-42").CombinedOutput()
	assert.NoError(t, err, "origin/workflow/issue-42 should exist")
}

func TestEnsureWorkBranchIsIdempotentAndReusesExisting(t *testing.T) {
	work := setupRepo(t)

	created, err := EnsureWorkBranch("workflow/issue-42", "main")
	require.NoError(t, err)
	assert.True(t, created)

	require.NoError(t, os.WriteFile(filepath.Join(work, "feature.txt"), []byte("code"), 0o644))
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "add", "feature.txt")
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "commit", "-q", "-m", "feature work")
	requireRun(t, work, "git", "push", "-q", "origin", "workflow/issue-42")

	created, err = EnsureWorkBranch("workflow/issue-42", "main")
	require.NoError(t, err)
	assert.False(t, created, "second call should reuse the existing branch, not recreate it")

	out, err := exec.Command("git", "show", "workflow/issue-42:feature.txt").CombinedOutput()
	require.NoError(t, err)
	assert.Equal(t, "code", string(out), "prior work-branch commits must survive re-ensuring")
}

func TestPushBranchPushesWithoutRequiringCheckout(t *testing.T) {
	work := setupRepo(t)

	_, err := EnsureWorkBranch("workflow/issue-42", "main")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(work, "feature.txt"), []byte("code"), 0o644))
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "add", "feature.txt")
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "commit", "-q", "-m", "feature work")

	// switch away, then push the work branch by name without checking it out
	requireRun(t, work, "git", "checkout", "-q", "main")
	require.NoError(t, PushBranch("workflow/issue-42"))

	branch, err := CurrentBranch()
	require.NoError(t, err)
	assert.Equal(t, "main", branch, "PushBranch should not change the current checkout")

	requireRun(t, "", "git", "fetch", "-q", "origin")
	out, err := exec.Command("git", "show", "origin/workflow/issue-42:feature.txt").CombinedOutput()
	require.NoError(t, err)
	assert.Equal(t, "code", string(out))
}

func TestRemoteBranchSHAMatchesRealTip(t *testing.T) {
	work := setupRepo(t)

	_, err := EnsureWorkBranch("workflow/issue-42", "main")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(work, "feature.txt"), []byte("code"), 0o644))
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "add", "feature.txt")
	requireRun(t, work, "git", "-c", "user.email=t@e.com", "-c", "user.name=T", "commit", "-q", "-m", "feature work")
	requireRun(t, work, "git", "push", "-q", "origin", "workflow/issue-42")

	requireRun(t, work, "git", "checkout", "-q", "main") // not checked out on the work branch

	sha, err := RemoteBranchSHA("workflow/issue-42")
	require.NoError(t, err)

	want, err := exec.Command("git", "rev-parse", "workflow/issue-42").Output()
	require.NoError(t, err)
	assert.Equal(t, strings.TrimSpace(string(want)), sha)
}
