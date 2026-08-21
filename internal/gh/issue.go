package gh

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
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

// nextLabelSet computes the label set after swapping from -> to, given the
// issue's current labels. If the swap already landed (to is present, from
// is not — e.g. a duplicate/retried call), it reports noop so the caller
// can skip the API call instead of erroring.
func nextLabelSet(current []string, from, to string) (next []string, noop bool, err error) {
	if !slices.Contains(current, from) {
		if slices.Contains(current, to) {
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("has neither %q nor %q (has: %v)", from, to, current)
	}

	next = make([]string, 0, len(current))
	for _, l := range current {
		if l != from {
			next = append(next, l)
		}
	}
	return append(next, to), false, nil
}

func SwapIssueLabel(issueNumber int, from, to string) error {
	current, err := IssueLabels(issueNumber)
	if err != nil {
		return err
	}

	next, noop, err := nextLabelSet(current, from, to)
	if err != nil {
		return fmt.Errorf("issue #%d %w", issueNumber, err)
	}
	if noop {
		return nil
	}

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
