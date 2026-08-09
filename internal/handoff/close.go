package handoff

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"time"
)

var Dispositions = []string{"addressed", "partial", "ignored", "unknown"}

func IsValidDisposition(d string) bool {
	return slices.Contains(Dispositions, d)
}

type GradedFinding struct {
	ID           string `json:"id"`
	Severity     string `json:"severity"`
	Summary      string `json:"summary"`
	Required     bool   `json:"required"`
	Disposition  string `json:"disposition"`
	PathsTouched int    `json:"paths_touched"`
	PathsTotal   int    `json:"paths_total"`
	Method       string `json:"method"`
}

type CloseCompleted struct {
	SchemaVersion         int             `json:"schema_version"`
	Ts                    string          `json:"ts"`
	IssueNumber           int             `json:"issue_number"`
	Phase                 string          `json:"phase"`
	Event                 string          `json:"event"`
	SessionID             *string         `json:"session_id"`
	Method                string          `json:"method"`
	SuggestionsApplicable bool            `json:"suggestions_applicable"`
	FindingsTotal         int             `json:"findings_total"`
	FindingsAddressed     int             `json:"findings_addressed"`
	FindingsPartial       int             `json:"findings_partial"`
	FindingsIgnored       int             `json:"findings_ignored"`
	FindingsUnknown       int             `json:"findings_unknown"`
	CriticalTotal         int             `json:"critical_total"`
	CriticalAddressed     int             `json:"critical_addressed"`
	MinorTotal            int             `json:"minor_total"`
	MinorAddressed        int             `json:"minor_addressed"`
	NotesTotal            int             `json:"notes_total"`
	NotesAddressed        int             `json:"notes_addressed"`
	CommitsSinceReview    int             `json:"commits_since_review"`
	Dispositions          []GradedFinding `json:"dispositions"`
}

type authoredDispositions struct {
	Dispositions []struct {
		ID          string `json:"id"`
		Disposition string `json:"disposition"`
	} `json:"dispositions"`
}

func FinalizeCloseGrade(dispositionsPath, reviewFindingsPath, outputPath string, issueNumber int, diffPaths []string, commitsSinceReview int, now time.Time) (*CloseCompleted, error) {
	reviewRaw, err := os.ReadFile(reviewFindingsPath)
	if err != nil {
		return nil, err
	}
	var reviewFindings ReviewFindings
	if err := json.Unmarshal(reviewRaw, &reviewFindings); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", reviewFindingsPath, err)
	}

	authoredRaw, err := os.ReadFile(dispositionsPath)
	if err != nil {
		return nil, err
	}
	var authored authoredDispositions
	if err := json.Unmarshal(authoredRaw, &authored); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", dispositionsPath, err)
	}

	dispositionByID := make(map[string]string, len(authored.Dispositions))
	for _, d := range authored.Dispositions {
		if !IsValidDisposition(d.Disposition) {
			return nil, fmt.Errorf("finding %s: invalid disposition %q, must be one of %v", d.ID, d.Disposition, Dispositions)
		}
		if _, dup := dispositionByID[d.ID]; dup {
			return nil, fmt.Errorf("finding %s: disposition given twice", d.ID)
		}
		dispositionByID[d.ID] = d.Disposition
	}
	if len(dispositionByID) != len(reviewFindings.Findings) {
		return nil, fmt.Errorf("%d finding(s) in review-findings.json but %d disposition(s) given — every finding needs exactly one, no invented extras", len(reviewFindings.Findings), len(dispositionByID))
	}

	diffSet := make(map[string]bool, len(diffPaths))
	for _, p := range diffPaths {
		diffSet[p] = true
	}

	result := &CloseCompleted{
		SchemaVersion:      1,
		Ts:                 isoTimestamp(now),
		IssueNumber:        issueNumber,
		Phase:              "close",
		Event:              "close_completed",
		Method:             "llm",
		CommitsSinceReview: commitsSinceReview,
		Dispositions:       make([]GradedFinding, 0, len(reviewFindings.Findings)),
	}

	for _, f := range reviewFindings.Findings {
		disposition, ok := dispositionByID[f.ID]
		if !ok {
			return nil, fmt.Errorf("finding %s from review-findings.json has no disposition", f.ID)
		}

		pathsTouched := 0
		for _, p := range f.Paths {
			if diffSet[p] {
				pathsTouched++
			}
		}

		result.Dispositions = append(result.Dispositions, GradedFinding{
			ID:           f.ID,
			Severity:     f.Severity,
			Summary:      f.Summary,
			Required:     f.Required,
			Disposition:  disposition,
			PathsTouched: pathsTouched,
			PathsTotal:   len(f.Paths),
			Method:       "llm",
		})

		result.FindingsTotal++
		addressedOrPartial := disposition == "addressed" || disposition == "partial"
		switch disposition {
		case "addressed":
			result.FindingsAddressed++
		case "partial":
			result.FindingsPartial++
		case "ignored":
			result.FindingsIgnored++
		case "unknown":
			result.FindingsUnknown++
		}
		switch f.Severity {
		case "critical":
			result.CriticalTotal++
			if addressedOrPartial {
				result.CriticalAddressed++
			}
		case "minor":
			result.MinorTotal++
			if addressedOrPartial {
				result.MinorAddressed++
			}
		case "note":
			result.NotesTotal++
			if addressedOrPartial {
				result.NotesAddressed++
			}
		}
	}
	result.SuggestionsApplicable = result.FindingsTotal > 0

	b, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	if err := os.WriteFile(outputPath, b, 0o644); err != nil {
		return nil, err
	}
	return result, nil
}

func AppendCloseCompleted(path string, event *CloseCompleted) error {
	return appendJSONLine(path, event)
}
