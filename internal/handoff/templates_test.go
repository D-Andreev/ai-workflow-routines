package handoff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitialTaskMDInterpolates(t *testing.T) {
	got := InitialTaskMD(42, "Add retries", "Notifications should retry on failure.")
	assert.Contains(t, got, "issue-42")
	assert.Contains(t, got, "Add retries")
	assert.Contains(t, got, "Notifications should retry on failure.")
}

func TestInitialLanguageMD(t *testing.T) {
	got := InitialLanguageMD()
	assert.Contains(t, got, "## Language")
}

func TestInitialRequirementsMDInterpolates(t *testing.T) {
	got := InitialRequirementsMD(42, "Notifications should retry on failure.")
	assert.Contains(t, got, "issue-42")
	assert.Contains(t, got, "Notifications should retry on failure.")
	assert.Contains(t, got, approvedSectionHeading)
}

func TestInitialImplementHandoffMDInterpolates(t *testing.T) {
	got := InitialImplementHandoffMD(42, "workflow/issue-42")
	assert.Contains(t, got, "issue-42")
	assert.Contains(t, got, "workflow/issue-42")
	for _, heading := range implementHandoffRequiredSections {
		assert.Contains(t, got, heading)
	}
}
