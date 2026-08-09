package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClarifyInitArgsValidation(t *testing.T) {
	valid := ClarifyInitArgs{
		Issue:      42,
		IssueURL:   "https://github.com/owner/repo/issues/42",
		Title:      "Add retries",
		BaseBranch: "main",
	}
	assert.NoError(t, validate.Struct(valid))

	cases := map[string]ClarifyInitArgs{
		"zero issue":          {IssueURL: valid.IssueURL, Title: valid.Title, BaseBranch: valid.BaseBranch},
		"missing issue url":   {Issue: 42, Title: valid.Title, BaseBranch: valid.BaseBranch},
		"bad issue url":       {Issue: 42, IssueURL: "not a url", Title: valid.Title, BaseBranch: valid.BaseBranch},
		"missing title":       {Issue: 42, IssueURL: valid.IssueURL, BaseBranch: valid.BaseBranch},
		"missing base branch": {Issue: 42, IssueURL: valid.IssueURL, Title: valid.Title},
	}
	for name, args := range cases {
		assert.Errorf(t, validate.Struct(args), "%s: expected validation error", name)
	}
}

func TestClarifyAnswerArgsValidation(t *testing.T) {
	valid := ClarifyAnswerArgs{
		Issue:                 42,
		QIndex:                1,
		Category:              "edge_case",
		RecommendationOutcome: "accepted_recommendation",
		Question:              "Retries for all channels or email only?",
	}
	assert.NoError(t, validate.Struct(valid))

	bad := valid
	bad.Category = "not_a_real_category"
	assert.Error(t, validate.Struct(bad))

	bad = valid
	bad.RecommendationOutcome = "not_a_real_outcome"
	assert.Error(t, validate.Struct(bad))

	bad = valid
	bad.QIndex = 0
	assert.Error(t, validate.Struct(bad))

	bad = valid
	bad.Question = ""
	assert.Error(t, validate.Struct(bad))
}

func TestClarifyApproveArgsValidation(t *testing.T) {
	assert.NoError(t, validate.Struct(ClarifyApproveArgs{Issue: 42, Header: "Locked in"}))
	assert.Error(t, validate.Struct(ClarifyApproveArgs{Issue: 0, Header: "Locked in"}))
	assert.Error(t, validate.Struct(ClarifyApproveArgs{Issue: 42, Header: ""}))
}
