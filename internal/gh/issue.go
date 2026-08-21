package gh

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func IssueLabels(issueNumber int) ([]string, error) {
	out, err := apiCall(fmt.Sprintf("reading labels for issue #%d", issueNumber),
		fmt.Sprintf("repos/{owner}/{repo}/issues/%d/labels", issueNumber), "--paginate", "--jq", ".[].name",
	)
	if err != nil {
		return nil, err
	}
	var labels []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			labels = append(labels, line)
		}
	}
	return labels, nil
}

func SwapIssueLabel(issueNumber int, from, to string) error {
	current, err := IssueLabels(issueNumber)
	if err != nil {
		return err
	}

	next := make([]string, 0, len(current))
	found := false
	for _, l := range current {
		if l == from {
			found = true
			continue
		}
		next = append(next, l)
	}
	if !found {
		return fmt.Errorf("issue #%d does not currently have label %q (has: %v)", issueNumber, from, current)
	}
	next = append(next, to)

	args := []string{fmt.Sprintf("repos/{owner}/{repo}/issues/%d", issueNumber), "--method", "PATCH"}
	for _, l := range next {
		args = append(args, "-f", "labels[]="+l)
	}
	_, err = apiCall(fmt.Sprintf("swapping label on issue #%d", issueNumber), args...)
	return err
}

func IssueCommentBody(issueNumber int, body string) error {
	return postBodyFile(body, func(bodyFile string) *exec.Cmd {
		return exec.Command("gh", "api", fmt.Sprintf("repos/{owner}/{repo}/issues/%d/comments", issueNumber), "--method", "POST", "-F", "body=@"+bodyFile)
	}, fmt.Sprintf("posting comment on issue #%d", issueNumber))
}

func postBodyFile(body string, buildCmd func(bodyFile string) *exec.Cmd, errContext string) error {
	if err := ensureGHOnPath(); err != nil {
		return err
	}

	f, err := os.CreateTemp("", "wfr-comment-*.md")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(body); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	out, err := buildCmd(f.Name()).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", errContext, err, strings.TrimSpace(string(out)))
	}
	return nil
}
