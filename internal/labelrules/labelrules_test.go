package labelrules

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidTransitions(t *testing.T) {
	valid := map[[2]string]bool{
		{Start, Clarify}:      true,
		{Clarify, Implement}:  true,
		{Implement, Review}:   true,
		{Review, HumanReview}: true,
		{HumanReview, Done}:   true,
	}

	for _, from := range allLabels {
		for _, to := range allLabels {
			want := valid[[2]string{from, to}]
			assert.Equal(t, want, ValidTransition(from, to), "ValidTransition(%q, %q)", from, to)
		}
	}
}

func TestValidateTransitionUnknownLabel(t *testing.T) {
	assert.Error(t, ValidateTransition("workflow:bogus", Clarify))
	assert.Error(t, ValidateTransition(Start, "workflow:bogus"))
}

func TestValidateTransitionRejectsSkippingAPhase(t *testing.T) {
	assert.Error(t, ValidateTransition(Start, Implement), "should not allow skipping clarify")
	assert.Error(t, ValidateTransition(Start, Start), "should not allow a no-op transition")
}

func TestIsWorkflowLabel(t *testing.T) {
	for _, l := range allLabels {
		assert.True(t, IsWorkflowLabel(l))
	}
	assert.False(t, IsWorkflowLabel("bug"))
}
