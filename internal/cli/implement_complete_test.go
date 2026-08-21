package cli

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunImplementCompleteErrorsWhenAlreadyDone(t *testing.T) {
	// Guards a bare retry from re-opening a second PR / reposting the
	// completion comment: once implement is already done, complete must
	// refuse before touching GitHub at all.
	setupReviewCompleteRepo(t, 42, `{
		"id": "issue-42",
		"issue_number": 42,
		"phase": "implement",
		"status": "done",
		"work_branch": "workflow/issue-42",
		"artifacts": {}
	}`)

	err := runImplementComplete(&cobra.Command{}, ImplementCompleteArgs{
		Issue:       42,
		BaseBranch:  "main",
		PRTitle:     "Add retries",
		PRBody:      "Closes #42",
		CommentBody: "Draft PR: {pr_url}",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "implement already completed")
}

func TestRunImplementCompleteErrorsWhenNotStarted(t *testing.T) {
	setupReviewCompleteRepo(t, 42, `{
		"id": "issue-42",
		"issue_number": 42,
		"phase": "clarify",
		"artifacts": {}
	}`)

	err := runImplementComplete(&cobra.Command{}, ImplementCompleteArgs{
		Issue:       42,
		BaseBranch:  "main",
		PRTitle:     "Add retries",
		PRBody:      "Closes #42",
		CommentBody: "Draft PR: {pr_url}",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "implement has not been started")
}
