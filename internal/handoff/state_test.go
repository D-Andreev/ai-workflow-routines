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
