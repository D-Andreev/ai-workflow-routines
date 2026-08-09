package handoff

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"time"
)

var QuestionCategories = []string{
	"scope", "behavior", "edge_case", "data_model", "api_contract",
	"error_handling", "security", "performance", "testing", "ops",
	"domain_language", "dependency",
}

var RecommendationOutcomes = []string{
	"skipped", "accepted_recommendation", "accepted_with_adjustment", "rejected_recommendation",
}

func IsValidCategory(c string) bool {
	return slices.Contains(QuestionCategories, c)
}

func IsValidRecommendationOutcome(o string) bool {
	return slices.Contains(RecommendationOutcomes, o)
}

// ClarifyTurn is one line of issues/{n}/metrics.jsonl, per metrics.md.
type ClarifyTurn struct {
	SchemaVersion         int     `json:"schema_version"`
	Ts                    string  `json:"ts"`
	IssueNumber           int     `json:"issue_number"`
	Phase                 string  `json:"phase"`
	Event                 string  `json:"event"`
	SessionID             *string `json:"session_id"`
	QIndex                int     `json:"q_index"`
	Category              string  `json:"category"`
	RecommendationOutcome string  `json:"recommendation_outcome"`
	Question              string  `json:"question"`
}

func NewClarifyTurn(issueNumber, qIndex int, category, outcome, question string, now time.Time) (ClarifyTurn, error) {
	if !IsValidCategory(category) {
		return ClarifyTurn{}, fmt.Errorf("invalid category %q, must be one of %v", category, QuestionCategories)
	}
	if !IsValidRecommendationOutcome(outcome) {
		return ClarifyTurn{}, fmt.Errorf("invalid recommendation_outcome %q, must be one of %v", outcome, RecommendationOutcomes)
	}
	return ClarifyTurn{
		SchemaVersion:         1,
		Ts:                    isoTimestamp(now),
		IssueNumber:           issueNumber,
		Phase:                 "clarify",
		Event:                 "clarify_turn",
		QIndex:                qIndex,
		Category:              category,
		RecommendationOutcome: outcome,
		Question:              question,
	}, nil
}

func AppendClarifyTurn(path string, turn ClarifyTurn) error {
	return appendJSONLine(path, turn)
}

type ReviewCompleted struct {
	SchemaVersion int     `json:"schema_version"`
	Ts            string  `json:"ts"`
	IssueNumber   int     `json:"issue_number"`
	Phase         string  `json:"phase"`
	Event         string  `json:"event"`
	SessionID     *string `json:"session_id"`
	Verdict       string  `json:"verdict"`
	CriticalCount int     `json:"critical_count"`
	MinorCount    int     `json:"minor_count"`
	NotesCount    int     `json:"notes_count"`
}

func NewReviewCompleted(issueNumber int, verdict string, criticalCount, minorCount, notesCount int, now time.Time) (ReviewCompleted, error) {
	if !IsValidVerdict(verdict) {
		return ReviewCompleted{}, fmt.Errorf("invalid verdict %q, must be one of %v", verdict, ReviewVerdicts)
	}
	return ReviewCompleted{
		SchemaVersion: 1,
		Ts:            isoTimestamp(now),
		IssueNumber:   issueNumber,
		Phase:         "review",
		Event:         "review_completed",
		Verdict:       verdict,
		CriticalCount: criticalCount,
		MinorCount:    minorCount,
		NotesCount:    notesCount,
	}, nil
}

func AppendReviewCompleted(path string, event ReviewCompleted) error {
	return appendJSONLine(path, event)
}

func appendJSONLine(path string, v any) error {
	line, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}
