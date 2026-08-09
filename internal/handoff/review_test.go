package handoff

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFinalizeReviewFindingsDerivesIdsAndRequired(t *testing.T) {
	path := filepath.Join(t.TempDir(), "review-findings.json")
	authored := `{"findings":[
		{"severity":"minor","summary":"missing cap on backoff","paths":["src/retry.ts"]},
		{"severity":"critical","summary":"race on shared state","paths":["src/worker.ts"]},
		{"severity":"note","summary":"consider extracting constant","paths":[]}
	]}`
	require.NoError(t, os.WriteFile(path, []byte(authored), 0o644))

	now := time.Date(2026, 7, 28, 14, 2, 0, 0, time.UTC)
	result, err := FinalizeReviewFindings(path, 42, 17, "APPROVE WITH NOTES", "a1b2c3", now)
	require.NoError(t, err)

	require.Len(t, result.Findings, 3)
	assert.Equal(t, "F1", result.Findings[0].ID)
	assert.False(t, result.Findings[0].Required, "minor should not be required")
	assert.Equal(t, "F2", result.Findings[1].ID)
	assert.True(t, result.Findings[1].Required, "critical should be required")
	assert.Equal(t, "F3", result.Findings[2].ID)
	assert.False(t, result.Findings[2].Required)

	assert.Equal(t, 1, result.SchemaVersion)
	assert.Equal(t, 42, result.IssueNumber)
	assert.Equal(t, 17, result.PRNumber)
	assert.Equal(t, "a1b2c3", result.ReviewHeadSHA)
	assert.Equal(t, "APPROVE WITH NOTES", result.Verdict)

	critical, minor, notes := result.Counts()
	assert.Equal(t, 1, critical)
	assert.Equal(t, 1, minor)
	assert.Equal(t, 1, notes)

	// file on disk was overwritten with the normalized document
	onDisk, err := os.ReadFile(path)
	require.NoError(t, err)
	var reloaded ReviewFindings
	require.NoError(t, json.Unmarshal(onDisk, &reloaded))
	assert.Equal(t, result.Findings, reloaded.Findings)
}

func TestFinalizeReviewFindingsEmptyIsValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "review-findings.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"findings":[]}`), 0o644))

	result, err := FinalizeReviewFindings(path, 1, 1, "APPROVE", "sha", time.Now())
	require.NoError(t, err)
	assert.Empty(t, result.Findings)
}

func TestFinalizeReviewFindingsRejectsBadSeverity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "review-findings.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"findings":[{"severity":"bogus","summary":"x","paths":[]}]}`), 0o644))

	_, err := FinalizeReviewFindings(path, 1, 1, "APPROVE", "sha", time.Now())
	assert.Error(t, err)
}

func TestFinalizeReviewFindingsRejectsMissingSummary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "review-findings.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"findings":[{"severity":"minor","summary":"","paths":[]}]}`), 0o644))

	_, err := FinalizeReviewFindings(path, 1, 1, "APPROVE", "sha", time.Now())
	assert.Error(t, err)
}

func TestValidateReviewReportComplete(t *testing.T) {
	valid := `# Review Report

## Verdict
APPROVE WITH NOTES

## Scenario verification
...

## Principles review
...

## Recommendation
Ship it.
`
	assert.NoError(t, ValidateReviewReportComplete(valid, "APPROVE WITH NOTES"))
	assert.Error(t, ValidateReviewReportComplete(valid, "APPROVE"), "mismatched verdict should fail")

	missingSection := "# Review Report\n\n## Verdict\nAPPROVE\n"
	assert.Error(t, ValidateReviewReportComplete(missingSection, "APPROVE"))
}

func TestIsValidVerdictAndSeverity(t *testing.T) {
	for _, v := range ReviewVerdicts {
		assert.True(t, IsValidVerdict(v))
	}
	assert.False(t, IsValidVerdict("LGTM"))

	for _, s := range ReviewSeverities {
		assert.True(t, IsValidSeverity(s))
	}
	assert.False(t, IsValidSeverity("blocker"))
}
