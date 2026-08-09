package gh

import (
	"fmt"
	"os/exec"
	"strings"
)

func CheckAvailable() error {
	if _, err := exec.LookPath("gh"); err != nil {
		return fmt.Errorf("gh CLI not found on PATH — install it from https://cli.github.com, authenticate, and retry")
	}

	out, err := exec.Command("gh", "auth", "status").CombinedOutput()
	if err != nil {
		return fmt.Errorf("gh is not authenticated — run `gh auth login` and retry: %s", strings.TrimSpace(string(out)))
	}

	return nil
}
