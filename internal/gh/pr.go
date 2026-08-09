package gh

import (
	"bytes"
	"encoding/json"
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

func FindPR(headBranch string) (number int, url string, err error) {
	out, err := exec.Command("gh", "pr", "list", "--head", headBranch, "--json", "number,url", "--jq", ".[0]").CombinedOutput()
	if err != nil {
		return 0, "", fmt.Errorf("finding PR for %s: %w: %s", headBranch, err, strings.TrimSpace(string(out)))
	}

	trimmed := strings.TrimSpace(string(out))
	if trimmed == "" || trimmed == "null" {
		return 0, "", fmt.Errorf("no open PR found for head branch %s", headBranch)
	}

	var pr struct {
		Number int    `json:"number"`
		URL    string `json:"url"`
	}
	if err := json.Unmarshal([]byte(trimmed), &pr); err != nil {
		return 0, "", fmt.Errorf("parsing PR list output: %w", err)
	}
	return pr.Number, pr.URL, nil
}

func PRCommentBody(prNumber int, body string) error {
	return postBodyFile(body, func(bodyFile string) *exec.Cmd {
		return exec.Command("gh", "pr", "comment", strconv.Itoa(prNumber), "--body-file", bodyFile)
	}, fmt.Sprintf("posting comment on PR #%d", prNumber))
}

func MergedPRHeadSHA(prNumber int) (string, error) {
	out, err := exec.Command("gh", "pr", "view", strconv.Itoa(prNumber), "--json", "state,headRefOid").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("resolving PR #%d: %w: %s", prNumber, err, strings.TrimSpace(string(out)))
	}

	var pr struct {
		State      string `json:"state"`
		HeadRefOid string `json:"headRefOid"`
	}
	if err := json.Unmarshal(out, &pr); err != nil {
		return "", fmt.Errorf("parsing gh pr view output: %w", err)
	}
	if pr.State != "MERGED" {
		return "", fmt.Errorf("PR #%d is not merged (state: %s)", prNumber, pr.State)
	}
	return pr.HeadRefOid, nil
}
