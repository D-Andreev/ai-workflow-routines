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

	out, err := exec.Command("gh", "api", "repos/{owner}/{repo}").CombinedOutput()
	if err != nil {
		return fmt.Errorf("gh is not usable against this repo — run `gh auth login` and retry: %s", strings.TrimSpace(string(out)))
	}

	return nil
}
