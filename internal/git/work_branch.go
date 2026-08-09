package git

import "strings"

func EnsureWorkBranch(branch, base string) (created bool, err error) {
	if _, err := run("fetch", "origin"); err != nil {
		return false, err
	}
	if _, err := run("rev-parse", "--verify", "origin/"+branch); err == nil {
		if _, err := run("checkout", "-B", branch, "origin/"+branch); err != nil {
			return false, err
		}
		return false, nil
	}

	if _, err := run("checkout", "-b", branch, "origin/"+base); err != nil {
		return false, err
	}
	if _, err := run("push", "-u", "origin", branch); err != nil {
		return false, err
	}
	return true, nil
}

func PushBranch(branch string) error {
	_, err := run("push", "origin", branch)
	return err
}

func Checkout(branch string) error {
	_, err := run("checkout", branch)
	return err
}

func RemoteBranchSHA(branch string) (string, error) {
	if _, err := run("fetch", "origin"); err != nil {
		return "", err
	}
	out, err := run("rev-parse", "origin/"+branch)
	return strings.TrimSpace(out), err
}
