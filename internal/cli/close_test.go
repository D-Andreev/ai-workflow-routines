package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCloseCompleteArgsValidation(t *testing.T) {
	assert.NoError(t, validate.Struct(CloseCompleteArgs{Issue: 42, Summary: "Reviewed the follow-ups."}))
	assert.Error(t, validate.Struct(CloseCompleteArgs{Issue: 0, Summary: "x"}))
	assert.Error(t, validate.Struct(CloseCompleteArgs{Issue: 42, Summary: ""}))
}
