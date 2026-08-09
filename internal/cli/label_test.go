package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLabelSwapArgsValidation(t *testing.T) {
	valid := LabelSwapArgs{Issue: 42, From: "workflow:start", To: "workflow:clarify"}
	assert.NoError(t, validate.Struct(valid))

	assert.Error(t, validate.Struct(LabelSwapArgs{Issue: 0, From: "workflow:start", To: "workflow:clarify"}))
	assert.Error(t, validate.Struct(LabelSwapArgs{Issue: 42, From: "", To: "workflow:clarify"}))
	assert.Error(t, validate.Struct(LabelSwapArgs{Issue: 42, From: "workflow:start", To: ""}))
}

func TestLabelSwapArgsValidationAllowsUnknownLabelsStructurally(t *testing.T) {
	args := LabelSwapArgs{Issue: 42, From: "workflow:bogus", To: "workflow:also-bogus"}
	assert.NoError(t, validate.Struct(args))
}
