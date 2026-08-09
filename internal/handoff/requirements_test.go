package handoff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateRequirementsCompleteRejectsTemplateShell(t *testing.T) {
	content := InitialRequirementsMD(42, "add retries")
	assert.Error(t, ValidateRequirementsComplete(content), "unfilled template should fail validation")
}

func TestValidateRequirementsCompleteAcceptsFilledDoc(t *testing.T) {
	content := `# Requirements: issue-42

## Original ask
Add retries

## Clarifications
| # | Question | Answer | Recommended |
|---|----------|--------|-------------|
| 1 | Retries for all channels or email only? | Email only | Email only |

## Acceptance criteria
- [ ] Retries apply to email notifications only
- [x] Backoff is exponential with a cap

## Approved by human
- [ ] Pending — say ` + "`approve requirements`" + ` in the session when ready
`
	assert.NoError(t, ValidateRequirementsComplete(content))
}

func TestValidateRequirementsCompleteMissingSection(t *testing.T) {
	content := "# Requirements: issue-1\n\n## Original ask\nfoo\n"
	assert.Error(t, ValidateRequirementsComplete(content))
}

func TestStripApprovedSectionRemovesBlockOnly(t *testing.T) {
	content := `# Requirements: issue-42

## Original ask
Add retries

## Acceptance criteria
- [ ] Retries apply to email notifications only

## Approved by human
- [x] Approved
`
	got := StripApprovedSection(content)
	assert.NotEqual(t, content, got)
	assert.NotContains(t, got, "## Approved by human")
	assert.Contains(t, got, "## Acceptance criteria")
	assert.Contains(t, got, "Retries apply to email notifications only")
}
