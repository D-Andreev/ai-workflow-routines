package gh

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func ensureGHOnPath() error {
	if _, err := exec.LookPath("gh"); err == nil {
		return nil
	}

	if err := installGH(); err != nil {
		return fmt.Errorf("gh CLI not found on PATH and automatic install failed (%w) — install it from https://cli.github.com, authenticate, and retry", err)
	}

	if _, err := exec.LookPath("gh"); err != nil {
		return fmt.Errorf("gh CLI not found on PATH — install it from https://cli.github.com, authenticate, and retry")
	}
	return nil
}

func installGH() error {
	switch {
	case runtime.GOOS == "linux" && os.Geteuid() == 0 && commandExists("apt-get"):
		fmt.Fprintln(os.Stderr, "wfr: gh CLI not found — installing via apt-get...")
		if out, err := exec.Command("apt-get", "update", "-qq").CombinedOutput(); err != nil {
			return fmt.Errorf("apt-get update: %w: %s", err, strings.TrimSpace(string(out)))
		}
		out, err := exec.Command("apt-get", "install", "-y", "gh").CombinedOutput()
		if err != nil {
			return fmt.Errorf("apt-get install gh: %w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	case runtime.GOOS == "darwin" && commandExists("brew"):
		fmt.Fprintln(os.Stderr, "wfr: gh CLI not found — installing via brew...")
		out, err := exec.Command("brew", "install", "gh").CombinedOutput()
		if err != nil {
			return fmt.Errorf("brew install gh: %w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	default:
		return fmt.Errorf("no supported package manager available for automatic install (need root + apt-get on Linux, or brew on macOS)")
	}
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
