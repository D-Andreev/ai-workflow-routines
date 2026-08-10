package gh

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func CreatePR(head, base, title, body string) (number int, url string, err error) {
	f, err := os.CreateTemp("", "wfr-pr-body-*.md")
	if err != nil {
		return 0, "", err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(body); err != nil {
		f.Close()
		return 0, "", err
	}
	if err := f.Close(); err != nil {
		return 0, "", err
	}

	out, err := apiCall("creating PR",
		"repos/{owner}/{repo}/pulls",
		"--method", "POST",
		"-f", "title="+title,
		"-f", "head="+head,
		"-f", "base="+base,
		"-f", "body=@"+f.Name(),
		"-F", "draft=true",
	)
	if err != nil {
		return 0, "", err
	}

	var pr struct {
		Number  int    `json:"number"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.Unmarshal(out, &pr); err != nil {
		return 0, "", fmt.Errorf("parsing gh api pulls response: %w", err)
	}
	return pr.Number, pr.HTMLURL, nil
}

func repoOwner() (string, error) {
	out, err := apiCall("resolving repo owner", "repos/{owner}/{repo}", "--jq", ".owner.login")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func FindPR(headBranch string) (number int, url string, err error) {
	owner, err := repoOwner()
	if err != nil {
		return 0, "", err
	}

	out, err := apiCall(fmt.Sprintf("finding PR for %s", headBranch),
		"repos/{owner}/{repo}/pulls",
		"-f", "head="+owner+":"+headBranch,
		"-f", "state=open",
	)
	if err != nil {
		return 0, "", err
	}

	var prs []struct {
		Number  int    `json:"number"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.Unmarshal(out, &prs); err != nil {
		return 0, "", fmt.Errorf("parsing PR list response: %w", err)
	}
	if len(prs) == 0 {
		return 0, "", fmt.Errorf("no open PR found for head branch %s", headBranch)
	}
	return prs[0].Number, prs[0].HTMLURL, nil
}

func PRCommentBody(prNumber int, body string) error {
	return postBodyFile(body, func(bodyFile string) *exec.Cmd {
		return exec.Command("gh", "api", fmt.Sprintf("repos/{owner}/{repo}/issues/%d/comments", prNumber), "--method", "POST", "-f", "body=@"+bodyFile)
	}, fmt.Sprintf("posting comment on PR #%d", prNumber))
}

func MergedPRHeadSHA(prNumber int) (string, error) {
	out, err := apiCall(fmt.Sprintf("resolving PR #%d", prNumber), "repos/{owner}/{repo}/pulls/"+strconv.Itoa(prNumber))
	if err != nil {
		return "", err
	}

	var pr struct {
		Merged bool `json:"merged"`
		Head   struct {
			SHA string `json:"sha"`
		} `json:"head"`
	}
	if err := json.Unmarshal(out, &pr); err != nil {
		return "", fmt.Errorf("parsing gh api pulls response: %w", err)
	}
	if !pr.Merged {
		return "", fmt.Errorf("PR #%d is not merged", prNumber)
	}
	return pr.Head.SHA, nil
}
