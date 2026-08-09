package cli

import (
	"testing"

	"github.com/D-Andreev/ai-workflow-routines/internal/handoff"
	"github.com/stretchr/testify/assert"
)

func TestReviewStartArgsValidation(t *testing.T) {
	assert.NoError(t, validate.Struct(ReviewStartArgs{Issue: 42}))
	assert.Error(t, validate.Struct(ReviewStartArgs{Issue: 0}))
}

func TestReviewCompleteArgsValidation(t *testing.T) {
	valid := ReviewCompleteArgs{Issue: 42, Verdict: "APPROVE", Summary: "Looks good."}
	assert.NoError(t, validate.Struct(valid))

	bad := valid
	bad.Issue = 0
	assert.Error(t, validate.Struct(bad))

	bad = valid
	bad.Verdict = ""
	assert.Error(t, validate.Struct(bad))

	bad = valid
	bad.Summary = ""
	assert.Error(t, validate.Struct(bad))

	// Notes is optional
	withNotes := valid
	withNotes.Notes = "- fix this"
	assert.NoError(t, validate.Struct(withNotes))
}

func TestReviewCompleteArgsValidationDoesNotCatchBadVerdict(t *testing.T) {
	args := ReviewCompleteArgs{Issue: 42, Verdict: "LGTM", Summary: "Looks good."}
	assert.NoError(t, validate.Struct(args), "struct validation alone doesn't know about the verdict enum")
	assert.False(t, handoff.IsValidVerdict(args.Verdict), "the manual check in RunE is what actually rejects it")
}
