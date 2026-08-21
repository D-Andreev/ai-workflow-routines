package handoff

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStateStatusSequence(t *testing.T) {
	now := time.Date(2026, 7, 28, 10, 0, 0, 0, time.UTC)
	s := NewState(42, "https://github.com/owner/repo/issues/42", "do the thing", "main", now)
	assert.Equal(t, StatusAIRunning, s.Status)
	assert.False(t, s.RequirementsApproved)

	s.ApplyAnswerTurn(now.Add(time.Minute))
	assert.Equal(t, StatusAwaitingHuman, s.Status)
	assert.Equal(t, 1, s.ClarifyRounds)

	require.NoError(t, s.ApplyApprove(now.Add(2*time.Minute)))
	assert.Equal(t, StatusDone, s.Status)
	assert.True(t, s.RequirementsApproved)
}

func TestHasHistoryEvent(t *testing.T) {
	now := time.Now()
	s := NewState(1, "https://github.com/o/r/issues/1", "t", "main", now)
	assert.False(t, s.HasHistoryEvent("comment:implement-session-start"))

	s.AppendHistory("implement", "comment:implement-session-start", now)
	assert.True(t, s.HasHistoryEvent("comment:implement-session-start"))
	assert.False(t, s.HasHistoryEvent("comment:review-session-start"))
}

func TestApplyApproveRejectsSecondCall(t *testing.T) {
	now := time.Now()
	s := NewState(1, "https://github.com/o/r/issues/1", "t", "main", now)
	require.NoError(t, s.ApplyApprove(now))
	assert.Error(t, s.ApplyApprove(now), "second approve should be rejected")
}

func TestApplyAnswerTurnMonotonicRounds(t *testing.T) {
	now := time.Now()
	s := NewState(1, "https://github.com/o/r/issues/1", "t", "main", now)
	for i := 1; i <= 5; i++ {
		s.ApplyAnswerTurn(now)
		assert.Equal(t, i, s.ClarifyRounds)
	}
}

func TestApplyImplementStartRequiresApprovedRequirements(t *testing.T) {
	now := time.Now()
	s := NewState(1, "https://github.com/o/r/issues/1", "t", "main", now)
	assert.Error(t, s.ApplyImplementStart("workflow/issue-1", now), "should reject starting implement before clarify approve")

	require.NoError(t, s.ApplyApprove(now))
	assert.NoError(t, s.ApplyImplementStart("workflow/issue-1", now))
	assert.Equal(t, "implement", s.Phase)
	assert.Equal(t, StatusAIRunning, s.Status)
	require.NotNil(t, s.WorkBranch)
	assert.Equal(t, "workflow/issue-1", *s.WorkBranch)
}

func TestApplyImplementCompleteSequence(t *testing.T) {
	now := time.Now()
	s := NewState(1, "https://github.com/o/r/issues/1", "t", "main", now)
	require.NoError(t, s.ApplyApprove(now))

	assert.Error(t, s.ApplyImplementComplete(17, "https://github.com/o/r/pull/17", now), "should reject completing before start")

	require.NoError(t, s.ApplyImplementStart("workflow/issue-1", now))
	require.NoError(t, s.ApplyImplementComplete(17, "https://github.com/o/r/pull/17", now))
	assert.Equal(t, StatusDone, s.Status)
	assert.Equal(t, "workflow:review", s.WorkflowLabel)
	require.NotNil(t, s.PRNumber)
	assert.Equal(t, 17, *s.PRNumber)
	require.NotNil(t, s.PRURL)
	assert.Equal(t, "https://github.com/o/r/pull/17", *s.PRURL)

	assert.Error(t, s.ApplyImplementComplete(18, "https://github.com/o/r/pull/18", now), "second complete should be rejected")
}

func TestApplyReviewStartRequiresWorkBranch(t *testing.T) {
	now := time.Now()
	s := NewState(1, "https://github.com/o/r/issues/1", "t", "main", now)
	assert.Error(t, s.ApplyReviewStart(now), "should reject starting review before implement")

	require.NoError(t, s.ApplyApprove(now))
	require.NoError(t, s.ApplyImplementStart("workflow/issue-1", now))
	assert.NoError(t, s.ApplyReviewStart(now))
	assert.Equal(t, "review", s.Phase)
	assert.Equal(t, StatusAIRunning, s.Status)
}

func TestApplyReviewCompleteSequence(t *testing.T) {
	now := time.Now()
	s := NewState(1, "https://github.com/o/r/issues/1", "t", "main", now)
	require.NoError(t, s.ApplyApprove(now))
	require.NoError(t, s.ApplyImplementStart("workflow/issue-1", now))

	assert.Error(t, s.ApplyReviewComplete("APPROVE", "sha1", 17, "https://github.com/o/r/pull/17", now), "should reject completing before start")

	require.NoError(t, s.ApplyReviewStart(now))
	require.NoError(t, s.ApplyReviewComplete("APPROVE WITH NOTES", "sha1", 17, "https://github.com/o/r/pull/17", now))
	assert.Equal(t, StatusDone, s.Status)
	assert.Equal(t, "workflow:human-review", s.WorkflowLabel)
	require.NotNil(t, s.ReviewVerdict)
	assert.Equal(t, "APPROVE WITH NOTES", *s.ReviewVerdict)
	require.NotNil(t, s.ReviewHeadSHA)
	assert.Equal(t, "sha1", *s.ReviewHeadSHA)

	assert.Error(t, s.ApplyReviewComplete("APPROVE", "sha2", 17, "https://github.com/o/r/pull/17", now), "second complete should be rejected")
}

func TestApplyCloseCompleteSequence(t *testing.T) {
	now := time.Now()
	s := NewState(1, "https://github.com/o/r/issues/1", "t", "main", now)
	require.NoError(t, s.ApplyApprove(now))
	require.NoError(t, s.ApplyImplementStart("workflow/issue-1", now))
	require.NoError(t, s.ApplyReviewStart(now))
	require.NoError(t, s.ApplyReviewComplete("APPROVE", "sha1", 17, "https://github.com/o/r/pull/17", now))

	require.NoError(t, s.ApplyCloseComplete(now, false))
	assert.Equal(t, "close", s.Phase)
	assert.Equal(t, StatusDone, s.Status)
	assert.Equal(t, "workflow:done", s.WorkflowLabel)

	assert.Error(t, s.ApplyCloseComplete(now, false), "second close should be rejected without rerun")
	assert.NoError(t, s.ApplyCloseComplete(now, true), "rerun should bypass the already-done rejection")
}

func TestStateSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	now := time.Date(2026, 7, 28, 10, 0, 0, 0, time.UTC)
	original := NewState(42, "https://github.com/owner/repo/issues/42", "do the thing", "main", now)

	require.NoError(t, original.Save(path))
	loaded, err := LoadState(path)
	require.NoError(t, err)

	assert.Equal(t, original.IssueNumber, loaded.IssueNumber)
	assert.Equal(t, original.HandoffPath, loaded.HandoffPath)
	assert.Equal(t, original.WorkflowLabel, loaded.WorkflowLabel)
	assert.Equal(t, len(original.History), len(loaded.History))
}
