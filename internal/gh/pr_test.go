package gh

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParsePRNumberFromURL(t *testing.T) {
	n, err := parsePRNumberFromURL("https://github.com/owner/repo/pull/17")
	assert.NoError(t, err)
	assert.Equal(t, 17, n)

	_, err = parsePRNumberFromURL("not a url")
	assert.Error(t, err)

	_, err = parsePRNumberFromURL("")
	assert.Error(t, err)
}
