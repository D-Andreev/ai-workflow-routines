package gh

import (
	"fmt"
	"os/exec"
	"strings"
)

func CheckAvailable() error {
	if err := ensureGHOnPath(); err != nil {
		return err
	}

	out, err := exec.Command("gh", "api", "repos/{owner}/{repo}").CombinedOutput()
	if err != nil {
		return fmt.Errorf("gh is not usable against this repo — run `gh auth login` and retry: %s", strings.TrimSpace(string(out)))
	}

	return nil
}
