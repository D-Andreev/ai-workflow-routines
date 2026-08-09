package handoff

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeReviewFindingsFixture(t *testing.T, path string) {
	t.Helper()
	content := `{
		"schema_version": 1,
		"issue_number": 42,
		"pr_number": 17,
		"review_head_sha": "abc123",
		"verdict": "APPROVE WITH NOTES",
		"created_at": "2026-07-26T14:02:00.000Z",
		"findings": [
			{"id": "F1", "severity": "minor", "summary": "no cap on backoff", "paths": ["src/retry.ts"], "required": false},
			{"id": "F2", "severity": "critical", "summary": "race on shared state", "paths": ["src/worker.ts", "src/state.ts"], "required": true}
		]
	}`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func TestFinalizeCloseGradeComputesCountsAndPathsTouched(t *testing.T) {
	dir := t.TempDir()
	reviewPath := filepath.Join(dir, "review-findings.json")
	dispositionsPath := filepath.Join(dir, "close-dispositions.json")
	outputPath := filepath.Join(dir, "findings-grade.json")

	writeReviewFindingsFixture(t, reviewPath)
	require.NoError(t, os.WriteFile(dispositionsPath, []byte(`{
		"dispositions": [
			{"id": "F1", "disposition": "addressed"},
			{"id": "F2", "disposition": "partial"}
		]
	}`), 0o644))

	diffPaths := []string{"src/retry.ts", "src/worker.ts"} // F2's src/state.ts NOT touched
	now := time.Date(2026, 7, 28, 18, 0, 0, 0, time.UTC)

	result, err := FinalizeCloseGrade(dispositionsPath, reviewPath, outputPath, 42, diffPaths, 3, now)
	require.NoError(t, err)

	assert.True(t, result.SuggestionsApplicable)
	assert.Equal(t, 2, result.FindingsTotal)
	assert.Equal(t, 1, result.FindingsAddressed)
	assert.Equal(t, 1, result.FindingsPartial)
	assert.Equal(t, 0, result.FindingsIgnored)
	assert.Equal(t, 0, result.FindingsUnknown)
	assert.Equal(t, 1, result.CriticalTotal)
	assert.Equal(t, 1, result.CriticalAddressed, "partial counts as addressed for the *_addressed totals")
	assert.Equal(t, 1, result.MinorTotal)
	assert.Equal(t, 1, result.MinorAddressed)
	assert.Equal(t, 3, result.CommitsSinceReview)
	assert.Equal(t, "llm", result.Method)

	require.Len(t, result.Dispositions, 2)
	assert.Equal(t, "F1", result.Dispositions[0].ID)
	assert.Equal(t, 1, result.Dispositions[0].PathsTouched)
	assert.Equal(t, 1, result.Dispositions[0].PathsTotal)
	assert.Equal(t, "F2", result.Dispositions[1].ID)
	assert.Equal(t, 1, result.Dispositions[1].PathsTouched, "only src/worker.ts of F2's two paths was touched")
	assert.Equal(t, 2, result.Dispositions[1].PathsTotal)

	onDisk, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	assert.Contains(t, string(onDisk), `"disposition": "addressed"`)
}

func TestFinalizeCloseGradeEmptyFindingsIsValid(t *testing.T) {
	dir := t.TempDir()
	reviewPath := filepath.Join(dir, "review-findings.json")
	dispositionsPath := filepath.Join(dir, "close-dispositions.json")
	outputPath := filepath.Join(dir, "findings-grade.json")

	require.NoError(t, os.WriteFile(reviewPath, []byte(`{"schema_version":1,"issue_number":1,"pr_number":1,"review_head_sha":"x","verdict":"APPROVE","created_at":"x","findings":[]}`), 0o644))
	require.NoError(t, os.WriteFile(dispositionsPath, []byte(`{"dispositions":[]}`), 0o644))

	result, err := FinalizeCloseGrade(dispositionsPath, reviewPath, outputPath, 1, nil, 0, time.Now())
	require.NoError(t, err)
	assert.False(t, result.SuggestionsApplicable)
	assert.Equal(t, 0, result.FindingsTotal)
	assert.Empty(t, result.Dispositions)
}

func TestFinalizeCloseGradeRejectsInventedFinding(t *testing.T) {
	dir := t.TempDir()
	reviewPath := filepath.Join(dir, "review-findings.json")
	dispositionsPath := filepath.Join(dir, "close-dispositions.json")
	outputPath := filepath.Join(dir, "findings-grade.json")

	writeReviewFindingsFixture(t, reviewPath)
	require.NoError(t, os.WriteFile(dispositionsPath, []byte(`{
		"dispositions": [
			{"id": "F1", "disposition": "addressed"},
			{"id": "F2", "disposition": "addressed"},
			{"id": "F99", "disposition": "addressed"}
		]
	}`), 0o644))

	_, err := FinalizeCloseGrade(dispositionsPath, reviewPath, outputPath, 42, nil, 0, time.Now())
	assert.Error(t, err, "extra/invented finding id should be rejected")
}

func TestFinalizeCloseGradeRejectsMissingFinding(t *testing.T) {
	dir := t.TempDir()
	reviewPath := filepath.Join(dir, "review-findings.json")
	dispositionsPath := filepath.Join(dir, "close-dispositions.json")
	outputPath := filepath.Join(dir, "findings-grade.json")

	writeReviewFindingsFixture(t, reviewPath)
	require.NoError(t, os.WriteFile(dispositionsPath, []byte(`{"dispositions": [{"id": "F1", "disposition": "addressed"}]}`), 0o644))

	_, err := FinalizeCloseGrade(dispositionsPath, reviewPath, outputPath, 42, nil, 0, time.Now())
	assert.Error(t, err, "F2 has no disposition, should be rejected")
}

func TestFinalizeCloseGradeRejectsBadDisposition(t *testing.T) {
	dir := t.TempDir()
	reviewPath := filepath.Join(dir, "review-findings.json")
	dispositionsPath := filepath.Join(dir, "close-dispositions.json")
	outputPath := filepath.Join(dir, "findings-grade.json")

	writeReviewFindingsFixture(t, reviewPath)
	require.NoError(t, os.WriteFile(dispositionsPath, []byte(`{
		"dispositions": [
			{"id": "F1", "disposition": "bogus"},
			{"id": "F2", "disposition": "addressed"}
		]
	}`), 0o644))

	_, err := FinalizeCloseGrade(dispositionsPath, reviewPath, outputPath, 42, nil, 0, time.Now())
	assert.Error(t, err)
}

func TestAppendCloseCompletedAppendOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metrics.jsonl")
	existing := `{"schema_version":1,"event":"seed"}` + "\n"
	require.NoError(t, os.WriteFile(path, []byte(existing), 0o644))

	event := &CloseCompleted{SchemaVersion: 1, IssueNumber: 42, Phase: "close", Event: "close_completed", Method: "llm"}
	require.NoError(t, AppendCloseCompleted(path, event))

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(got), existing)
	assert.Contains(t, string(got), `"close_completed"`)
}
