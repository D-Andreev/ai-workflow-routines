package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestImplementStartArgsValidation(t *testing.T) {
	assert.NoError(t, validate.Struct(ImplementStartArgs{Issue: 42, BaseBranch: "main"}))
	assert.Error(t, validate.Struct(ImplementStartArgs{Issue: 0, BaseBranch: "main"}))
	assert.Error(t, validate.Struct(ImplementStartArgs{Issue: 42, BaseBranch: ""}))
}

func TestImplementCompleteArgsValidation(t *testing.T) {
	valid := ImplementCompleteArgs{Issue: 42, BaseBranch: "main", PRTitle: "Add retries", PRBody: "Closes #42", CommentBody: "Draft PR: {pr_url}"}
	assert.NoError(t, validate.Struct(valid))

	bad := valid
	bad.Issue = 0
	assert.Error(t, validate.Struct(bad))

	bad = valid
	bad.BaseBranch = ""
	assert.Error(t, validate.Struct(bad))

	bad = valid
	bad.PRTitle = ""
	assert.Error(t, validate.Struct(bad))

	bad = valid
	bad.PRBody = ""
	assert.Error(t, validate.Struct(bad))

	bad = valid
	bad.CommentBody = ""
	assert.Error(t, validate.Struct(bad))
}

func TestWorkBranchName(t *testing.T) {
	assert.Equal(t, "workflow/issue-42", workBranchName(42))
}
