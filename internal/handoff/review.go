package handoff

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

var ReviewVerdicts = []string{"APPROVE", "APPROVE WITH NOTES", "REQUEST CHANGES"}

func IsValidVerdict(v string) bool {
	return slices.Contains(ReviewVerdicts, v)
}

var ReviewSeverities = []string{"critical", "minor", "note"}

func IsValidSeverity(s string) bool {
	return slices.Contains(ReviewSeverities, s)
}

func requiredForSeverity(severity string) bool {
	return severity == "critical"
}

type ReviewFinding struct {
	ID       string   `json:"id"`
	Severity string   `json:"severity"`
	Summary  string   `json:"summary"`
	Paths    []string `json:"paths"`
	Required bool     `json:"required"`
}

type ReviewFindings struct {
	SchemaVersion int             `json:"schema_version"`
	IssueNumber   int             `json:"issue_number"`
	PRNumber      int             `json:"pr_number"`
	ReviewHeadSHA string          `json:"review_head_sha"`
	Verdict       string          `json:"verdict"`
	CreatedAt     string          `json:"created_at"`
	Findings      []ReviewFinding `json:"findings"`
}

func (rf *ReviewFindings) Counts() (critical, minor, notes int) {
	for _, f := range rf.Findings {
		switch f.Severity {
		case "critical":
			critical++
		case "minor":
			minor++
		case "note":
			notes++
		}
	}
	return
}

type authoredReviewFindings struct {
	Findings []struct {
		Severity string   `json:"severity"`
		Summary  string   `json:"summary"`
		Paths    []string `json:"paths"`
	} `json:"findings"`
}

func FinalizeReviewFindings(path string, issueNumber, prNumber int, verdict, reviewHeadSHA string, now time.Time) (*ReviewFindings, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var authored authoredReviewFindings
	if err := json.Unmarshal(raw, &authored); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}

	findings := make([]ReviewFinding, 0, len(authored.Findings))
	for i, f := range authored.Findings {
		if !IsValidSeverity(f.Severity) {
			return nil, fmt.Errorf("finding %d: invalid severity %q, must be one of %v", i+1, f.Severity, ReviewSeverities)
		}
		if f.Summary == "" {
			return nil, fmt.Errorf("finding %d: summary is required", i+1)
		}
		findings = append(findings, ReviewFinding{
			ID:       fmt.Sprintf("F%d", i+1),
			Severity: f.Severity,
			Summary:  f.Summary,
			Paths:    f.Paths,
			Required: requiredForSeverity(f.Severity),
		})
	}

	result := &ReviewFindings{
		SchemaVersion: 1,
		IssueNumber:   issueNumber,
		PRNumber:      prNumber,
		ReviewHeadSHA: reviewHeadSHA,
		Verdict:       verdict,
		CreatedAt:     isoTimestamp(now),
		Findings:      findings,
	}

	b, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return nil, err
	}
	return result, nil
}

var reviewReportRequiredSections = []string{
	"## Verdict", "## Scenario verification", "## Principles review", "## Recommendation",
}

func ValidateReviewReportComplete(content, verdict string) error {
	for _, heading := range reviewReportRequiredSections {
		if !strings.Contains(content, heading) {
			return fmt.Errorf("missing required section %q", heading)
		}
	}
	got := strings.TrimSpace(section(content, "## Verdict"))
	if got != verdict {
		return fmt.Errorf("## Verdict section says %q but --verdict is %q", got, verdict)
	}
	return nil
}
