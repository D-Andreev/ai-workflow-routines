package git

func CheckoutStateBranch(branch string) error {
	if _, err := run("fetch", "origin"); err != nil {
		return err
	}
	_, err := run("checkout", "-B", branch, "origin/"+branch)
	return err
}

func CommitAndPush(branch, message string, paths []string) error {
	args := append([]string{"add"}, paths...)
	if _, err := run(args...); err != nil {
		return err
	}
	if _, err := run("commit", "-m", message); err != nil {
		return err
	}
	_, err := run("push", "origin", branch)
	return err
}
