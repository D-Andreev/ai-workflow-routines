package git

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func run(args ...string) (string, error) {
	out, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func CurrentBranch() (string, error) {
	out, err := run("branch", "--show-current")
	return strings.TrimSpace(out), err
}

func StateBranchExists(branch string) (bool, error) {
	if _, err := run("fetch", "origin"); err != nil {
		return false, err
	}
	if _, err := run("rev-parse", "--verify", "origin/"+branch); err != nil {
		return false, nil
	}
	return true, nil
}

func EnsureStateBranch(branch, readme string) error {
	if _, err := run("fetch", "origin"); err != nil {
		return err
	}
	if _, err := run("rev-parse", "--verify", "origin/"+branch); err == nil {
		return nil
	}

	current, err := CurrentBranch()
	if err != nil {
		return err
	}

	if _, err := run("checkout", "--orphan", branch); err != nil {
		return err
	}
	_, _ = run("rm", "-rf", ".")
	if err := os.MkdirAll("issues", 0o755); err != nil {
		return err
	}
	if err := os.WriteFile("README.md", []byte(readme), 0o644); err != nil {
		return err
	}
	if _, err := run("add", "README.md"); err != nil {
		return err
	}
	if _, err := run("commit", "-m", "workflow: init state branch"); err != nil {
		return err
	}
	if _, err := run("push", "-u", "origin", branch); err != nil {
		return err
	}
	_, err = run("checkout", current)
	return err
}
