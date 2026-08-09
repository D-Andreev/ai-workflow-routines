package bootstrap

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTemplatesEmbedded(t *testing.T) {
	assert.NotEmpty(t, ProjectMD, "ProjectMD should not be empty")
	assert.NotEmpty(t, GotchasMD, "GotchasMD should not be empty")
	assert.NotEmpty(t, StateBranchReadme, "StateBranchReadme should not be empty")

	assert.Contains(t, ProjectMD, "# Language")
	assert.Contains(t, GotchasMD, "# Gotchas")
	assert.Contains(t, StateBranchReadme, "Workflow state")
}
