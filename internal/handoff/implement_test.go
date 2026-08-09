package handoff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateImplementHandoffCompleteRejectsTemplateShell(t *testing.T) {
	content := InitialImplementHandoffMD(42, "workflow/issue-42")
	assert.Error(t, ValidateImplementHandoffComplete(content), "unfilled template should fail validation")
}

func TestValidateImplementHandoffCompleteAcceptsFilledDoc(t *testing.T) {
	content := `# Implement handoff: issue-42

## Summary
Added retry logic with exponential backoff.

## Branch
workflow/issue-42

## Changes
- src/notifications/retry.ts: new retry wrapper

## TDD cycles
1. red: test for immediate retry; green: naive retry; refactor: extract backoff

## Test results
All tests pass (12/12).

## Acceptance criteria
- [x] Retries apply to email notifications only

## Suggested review scenarios
- Trigger a failure and confirm backoff timing
`
	assert.NoError(t, ValidateImplementHandoffComplete(content))
}

func TestValidateImplementHandoffCompleteMissingSection(t *testing.T) {
	content := "# Implement handoff: issue-1\n\n## Summary\nDid the thing.\n"
	assert.Error(t, ValidateImplementHandoffComplete(content))
}
