package gh

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func CreatePR(head, base, title, body string) (number int, url string, err error) {
	cmd := exec.Command("gh", "pr", "create",
		"--draft",
		"--head", head,
		"--base", base,
		"--title", title,
		"--body", body,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return 0, "", fmt.Errorf("creating PR: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	url = strings.TrimSpace(string(out))
	number, err = parsePRNumberFromURL(url)
	if err != nil {
		return 0, url, fmt.Errorf("parsing PR number from URL %q: %w", url, err)
	}
	return number, url, nil
}

func parsePRNumberFromURL(url string) (int, error) {
	idx := strings.LastIndex(url, "/")
	if idx == -1 || idx == len(url)-1 {
		return 0, fmt.Errorf("unexpected PR URL shape")
	}
	return strconv.Atoi(url[idx+1:])
}
