package handoff

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	StatusAIRunning     = "ai_running"
	StatusAwaitingHuman = "awaiting_human"
	StatusDone          = "done"
)

const stateBranch = "workflow/state"

type HistoryEvent struct {
	Phase string `json:"phase"`
	Event string `json:"event"`
	At    string `json:"at"`
	Note  string `json:"note,omitempty"`
}

type Artifacts struct {
	Task              string `json:"task"`
	Language          string `json:"language"`
	Requirements      string `json:"requirements"`
	Adrs              string `json:"adrs"`
	ImplementHandoff  string `json:"implement_handoff"`
	ReviewReport      string `json:"review_report"`
	ReviewFindings    string `json:"review_findings"`
	FindingsGrade     string `json:"findings_grade"`
	ComprehensionTest string `json:"comprehension_test"`
	Retro             string `json:"retro"`
}

func defaultArtifacts() Artifacts {
	return Artifacts{
		Task:              "task.md",
		Language:          "language.md",
		Requirements:      "requirements.md",
		Adrs:              "adrs.md",
		ImplementHandoff:  "implement-handoff.md",
		ReviewReport:      "review-report.md",
		ReviewFindings:    "review-findings.json",
		FindingsGrade:     "findings-grade.json",
		ComprehensionTest: "comprehension-test.md",
		Retro:             "retro.md",
	}
}

type State struct {
	ID                   string         `json:"id"`
	IssueNumber          int            `json:"issue_number"`
	IssueURL             string         `json:"issue_url"`
	Mode                 string         `json:"mode"`
	Task                 string         `json:"task"`
	Phase                string         `json:"phase"`
	Status               string         `json:"status"`
	WorkflowLabel        string         `json:"workflow_label"`
	BaseBranch           string         `json:"base_branch"`
	StateBranch          string         `json:"state_branch"`
	WorkBranch           *string        `json:"work_branch"`
	HandoffPath          string         `json:"handoff_path"`
	RequirementsApproved bool           `json:"requirements_approved"`
	ClarifyRounds        int            `json:"clarify_rounds"`
	ReviewVerdict        *string        `json:"review_verdict"`
	ReviewHeadSHA        *string        `json:"review_head_sha"`
	PRNumber             *int           `json:"pr_number"`
	PRURL                *string        `json:"pr_url"`
	CreatedAt            string         `json:"created_at"`
	UpdatedAt            string         `json:"updated_at"`
	LastSessionURL       *string        `json:"last_session_url"`
	History              []HistoryEvent `json:"history"`
	HumanFeedback        []any          `json:"human_feedback"`
	ComprehensionAttempt int            `json:"comprehension_attempt"`
	ComprehensionPassed  bool           `json:"comprehension_passed"`
	ComprehensionSkipped bool           `json:"comprehension_skipped"`
	Artifacts            Artifacts      `json:"artifacts"`
}

func isoTimestamp(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

func NewState(issueNumber int, issueURL, task, baseBranch string, now time.Time) *State {
	ts := isoTimestamp(now)
	handoffPath := filepath.Join("issues", strconv.Itoa(issueNumber))
	return &State{
		ID:                   "issue-" + strconv.Itoa(issueNumber),
		IssueNumber:          issueNumber,
		IssueURL:             issueURL,
		Mode:                 "feature",
		Task:                 task,
		Phase:                "clarify",
		Status:               StatusAIRunning,
		WorkflowLabel:        "workflow:clarify",
		BaseBranch:           baseBranch,
		StateBranch:          stateBranch,
		WorkBranch:           nil,
		HandoffPath:          filepath.ToSlash(handoffPath),
		RequirementsApproved: false,
		ClarifyRounds:        0,
		CreatedAt:            ts,
		UpdatedAt:            ts,
		History: []HistoryEvent{
			{Phase: "clarify", Event: "handoff_initialized", At: ts, Note: "state_branch=" + stateBranch + " path=" + filepath.ToSlash(handoffPath)},
			{Phase: "clarify", Event: "started", At: ts, Note: "base_branch=" + baseBranch},
		},
		HumanFeedback: []any{},
		Artifacts:     defaultArtifacts(),
	}
}

func LoadState(path string) (*State, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *State) Save(path string) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

func (s *State) ApplyAnswerTurn(now time.Time) {
	s.ClarifyRounds++
	s.UpdatedAt = isoTimestamp(now)
	s.Status = StatusAwaitingHuman
}

func (s *State) ApplyApprove(now time.Time) error {
	if s.RequirementsApproved {
		return errors.New("requirements already approved for this issue")
	}
	ts := isoTimestamp(now)
	s.RequirementsApproved = true
	s.Status = StatusDone
	s.UpdatedAt = ts
	s.History = append(s.History, HistoryEvent{Phase: "clarify", Event: "human_approved", At: ts})
	return nil
}

func (s *State) AppendHistory(phase, event string, now time.Time) {
	ts := isoTimestamp(now)
	s.UpdatedAt = ts
	s.History = append(s.History, HistoryEvent{Phase: phase, Event: event, At: ts})
}

// HasHistoryEvent reports whether event has already been recorded, for any
// phase. Used to make once-per-phase-run GitHub side effects (e.g. a
// checkpointed issue comment) idempotent against a duplicate/retried call.
func (s *State) HasHistoryEvent(event string) bool {
	for _, h := range s.History {
		if h.Event == event {
			return true
		}
	}
	return false
}

func (s *State) ApplyImplementStart(workBranch string, now time.Time) error {
	if !s.RequirementsApproved {
		return errors.New("requirements_approved is false — clarify must complete before implement starts")
	}
	s.Phase = "implement"
	s.Status = StatusAIRunning
	s.WorkBranch = &workBranch
	s.AppendHistory("implement", "started", now)
	return nil
}

func (s *State) ApplyImplementComplete(prNumber int, prURL string, now time.Time) error {
	if s.WorkBranch == nil {
		return errors.New("implement has not been started for this issue")
	}
	if s.Status == StatusDone {
		return errors.New("implement already completed for this issue")
	}
	s.Status = StatusDone
	s.WorkflowLabel = "workflow:review"
	s.PRNumber = &prNumber
	s.PRURL = &prURL
	s.AppendHistory("implement", "phase_completed", now)
	return nil
}

func (s *State) ApplyReviewStart(now time.Time) error {
	if s.WorkBranch == nil {
		return errors.New("work_branch is not set — implement must complete before review starts")
	}
	s.Phase = "review"
	s.Status = StatusAIRunning
	s.AppendHistory("review", "started", now)
	return nil
}

func (s *State) ApplyReviewComplete(verdict, reviewHeadSHA string, prNumber int, prURL string, now time.Time) error {
	if s.Phase != "review" {
		return errors.New("review has not been started for this issue")
	}
	if s.ReviewVerdict != nil {
		return errors.New("review already completed for this issue")
	}
	s.ReviewVerdict = &verdict
	s.ReviewHeadSHA = &reviewHeadSHA
	s.PRNumber = &prNumber
	s.PRURL = &prURL
	s.Status = StatusDone
	s.WorkflowLabel = "workflow:human-review"
	s.AppendHistory("review", "phase_completed", now)
	s.AppendHistory("review", "pr_comment_posted", now)
	return nil
}

func (s *State) ApplyCloseComplete(now time.Time, rerun bool) error {
	if s.WorkflowLabel == "workflow:done" && !rerun {
		return errors.New("close already completed for this issue")
	}
	s.Phase = "close"
	s.Status = StatusDone
	s.WorkflowLabel = "workflow:done"
	s.AppendHistory("close", "findings_graded", now)
	s.AppendHistory("close", "phase_completed", now)
	return nil
}
