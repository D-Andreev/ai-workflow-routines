package gh

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNextLabelSetSwapsFromToTo(t *testing.T) {
	next, noop, err := nextLabelSet([]string{"workflow:start", "bug"}, "workflow:start", "workflow:clarify")
	assert.NoError(t, err)
	assert.False(t, noop)
	assert.ElementsMatch(t, []string{"bug", "workflow:clarify"}, next)
}

func TestNextLabelSetIsNoopWhenAlreadySwapped(t *testing.T) {
	// A duplicate/retried call after the swap already landed should not error.
	next, noop, err := nextLabelSet([]string{"workflow:clarify", "bug"}, "workflow:start", "workflow:clarify")
	assert.NoError(t, err)
	assert.True(t, noop)
	assert.Nil(t, next)
}

func TestNextLabelSetErrorsWhenNeitherLabelPresent(t *testing.T) {
	_, noop, err := nextLabelSet([]string{"bug"}, "workflow:start", "workflow:clarify")
	assert.Error(t, err)
	assert.False(t, noop)
	assert.Contains(t, err.Error(), `has neither "workflow:start" nor "workflow:clarify"`)
}
