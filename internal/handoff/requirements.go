package handoff

import (
	"fmt"
	"strings"
)

const approvedSectionHeading = "## Approved by human"

func ValidateRequirementsComplete(content string) error {
	for _, heading := range []string{"## Original ask", "## Clarifications", "## Acceptance criteria"} {
		if !strings.Contains(content, heading) {
			return fmt.Errorf("missing required section %q", heading)
		}
	}

	clarifications := section(content, "## Clarifications")
	rows := 0
	for _, line := range strings.Split(clarifications, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "|") && !strings.Contains(line, "---") && !strings.HasPrefix(line, "| # |") {
			rows++
		}
	}
	if rows == 0 {
		return fmt.Errorf("## Clarifications table has no rows")
	}

	criteria := section(content, "## Acceptance criteria")
	items := 0
	for _, line := range strings.Split(criteria, "\n") {
		line = strings.TrimSpace(line)
		rest, ok := cutChecklistPrefix(line)
		if !ok {
			continue
		}
		if rest != "" && rest != "..." {
			items++
		}
	}
	if items == 0 {
		return fmt.Errorf("## Acceptance criteria has no real items")
	}

	return nil
}

func StripApprovedSection(content string) string {
	lines := strings.Split(content, "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == approvedSectionHeading {
			start = i
			break
		}
	}
	if start == -1 {
		return strings.TrimRight(content, "\n") + "\n"
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "## ") {
			end = i
			break
		}
	}
	out := append(append([]string{}, lines[:start]...), lines[end:]...)
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
}

func cutChecklistPrefix(line string) (string, bool) {
	for _, prefix := range []string{"- [ ]", "- [x]", "- [X]"} {
		if rest, ok := strings.CutPrefix(line, prefix); ok {
			return strings.TrimSpace(rest), true
		}
	}
	return "", false
}

func section(content, heading string) string {
	lines := strings.Split(content, "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == heading {
			start = i + 1
			break
		}
	}
	if start == -1 {
		return ""
	}
	end := len(lines)
	for i := start; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "## ") {
			end = i
			break
		}
	}
	return strings.Join(lines[start:end], "\n")
}
