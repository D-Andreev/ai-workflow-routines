package cli

import (
	"path/filepath"
	"testing"

	"github.com/D-Andreev/ai-workflow-routines/internal/handoff"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunIssueCommentSkipsDuplicateWhenCheckpointAlreadyRecorded(t *testing.T) {
	dir := setupReviewCompleteRepo(t, 42, `{
		"id": "issue-42",
		"issue_number": 42,
		"phase": "implement",
		"artifacts": {},
		"history": [{"phase": "implement", "event": "comment:implement-session-start", "at": "2026-01-01T00:00:00.000Z"}]
	}`)

	err := runIssueComment(&cobra.Command{}, IssueCommentArgs{
		Issue:      42,
		Body:       "Starting implementation on this...",
		Checkpoint: "implement-session-start",
	})
	// Must return before ever touching gh (no gh binary needed) — the
	// checkpoint is already in history, so this is a no-op, not an error.
	require.NoError(t, err)

	state, err := handoff.LoadState(filepath.Join(dir, "state.json"))
	require.NoError(t, err)
	assert.Len(t, state.History, 1, "no new history event should be appended for a skipped duplicate")
}
