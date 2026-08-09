package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIssueCommentArgsValidation(t *testing.T) {
	assert.NoError(t, validate.Struct(IssueCommentArgs{Issue: 42, Body: "hello"}))
	assert.Error(t, validate.Struct(IssueCommentArgs{Issue: 0, Body: "hello"}))
	assert.Error(t, validate.Struct(IssueCommentArgs{Issue: 42, Body: ""}))
}
