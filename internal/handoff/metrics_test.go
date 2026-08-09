package handoff

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClarifyTurnRejectsBadCategory(t *testing.T) {
	_, err := NewClarifyTurn(1, 1, "not_a_category", "accepted_recommendation", "q?", time.Now())
	assert.Error(t, err)
}

func TestNewClarifyTurnRejectsBadOutcome(t *testing.T) {
	_, err := NewClarifyTurn(1, 1, "scope", "not_an_outcome", "q?", time.Now())
	assert.Error(t, err)
}

func TestNewClarifyTurnAcceptsValidEnums(t *testing.T) {
	for _, c := range QuestionCategories {
		for _, o := range RecommendationOutcomes {
			_, err := NewClarifyTurn(1, 1, c, o, "q?", time.Now())
			assert.NoErrorf(t, err, "category=%q outcome=%q", c, o)
		}
	}
}

func TestAppendClarifyTurnAppendOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metrics.jsonl")
	existing := `{"schema_version":1,"event":"seed"}` + "\n"
	require.NoError(t, os.WriteFile(path, []byte(existing), 0o644))

	turn, err := NewClarifyTurn(42, 1, "scope", "accepted_recommendation", "in or out?", time.Now())
	require.NoError(t, err)
	require.NoError(t, AppendClarifyTurn(path, turn))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(got), existing), "prior line was not preserved byte-identical")

	lines := strings.Split(strings.TrimRight(string(got), "\n"), "\n")
	require.Len(t, lines, 2)

	var appended ClarifyTurn
	require.NoError(t, json.Unmarshal([]byte(lines[1]), &appended))
	assert.Equal(t, "scope", appended.Category)
	assert.Equal(t, 42, appended.IssueNumber)
}

func TestNewReviewCompletedRejectsBadVerdict(t *testing.T) {
	_, err := NewReviewCompleted(1, "LGTM", 0, 0, 0, time.Now())
	assert.Error(t, err)
}

func TestAppendReviewCompletedAppendOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metrics.jsonl")
	existing := `{"schema_version":1,"event":"seed"}` + "\n"
	require.NoError(t, os.WriteFile(path, []byte(existing), 0o644))

	event, err := NewReviewCompleted(42, "APPROVE WITH NOTES", 0, 1, 1, time.Now())
	require.NoError(t, err)
	require.NoError(t, AppendReviewCompleted(path, event))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(got), existing))

	lines := strings.Split(strings.TrimRight(string(got), "\n"), "\n")
	require.Len(t, lines, 2)

	var appended ReviewCompleted
	require.NoError(t, json.Unmarshal([]byte(lines[1]), &appended))
	assert.Equal(t, "APPROVE WITH NOTES", appended.Verdict)
	assert.Equal(t, 1, appended.MinorCount)
	assert.Equal(t, 1, appended.NotesCount)
}
