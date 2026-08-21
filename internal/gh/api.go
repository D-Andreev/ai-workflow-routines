package gh

import (
	"fmt"
	"os/exec"
	"strings"
)

func apiCall(errContext string, args ...string) ([]byte, error) {
	if err := ensureGHOnPath(); err != nil {
		return nil, err
	}
	out, err := exec.Command("gh", append([]string{"api"}, args...)...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", errContext, err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

func isHTTPStatus(err error, code string) bool {
	return err != nil && strings.Contains(err.Error(), "HTTP "+code)
}
