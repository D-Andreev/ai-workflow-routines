package gh

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func IssueLabels(issueNumber int) ([]string, error) {
	out, err := exec.Command("gh", "issue", "view", strconv.Itoa(issueNumber), "--json", "labels", "--jq", ".labels[].name").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("reading labels for issue #%d: %w: %s", issueNumber, err, strings.TrimSpace(string(out)))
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
	out, err := exec.Command("gh", "issue", "edit", strconv.Itoa(issueNumber),
		"--remove-label", from,
		"--add-label", to,
	).CombinedOutput()
	if err != nil {
		return fmt.Errorf("swapping label on issue #%d: %w: %s", issueNumber, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func IssueCommentBody(issueNumber int, body string) error {
	return postBodyFile(body, func(bodyFile string) *exec.Cmd {
		return exec.Command("gh", "issue", "comment", strconv.Itoa(issueNumber), "--body-file", bodyFile)
	}, fmt.Sprintf("posting comment on issue #%d", issueNumber))
}

func postBodyFile(body string, buildCmd func(bodyFile string) *exec.Cmd, errContext string) error {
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
