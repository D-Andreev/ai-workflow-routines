package labelrules

import (
	"fmt"
	"slices"
)

const (
	Start       = "workflow:start"
	Clarify     = "workflow:clarify"
	Implement   = "workflow:implement"
	Review      = "workflow:review"
	HumanReview = "workflow:human-review"
	Done        = "workflow:done"
)

var allLabels = []string{Start, Clarify, Implement, Review, HumanReview, Done}

var transitions = map[string]string{
	Start:       Clarify,
	Clarify:     Implement,
	Implement:   Review,
	Review:      HumanReview,
	HumanReview: Done,
}

func IsWorkflowLabel(label string) bool {
	return slices.Contains(allLabels, label)
}

func ValidTransition(from, to string) bool {
	want, ok := transitions[from]
	return ok && want == to
}

func ValidateTransition(from, to string) error {
	if !IsWorkflowLabel(from) {
		return fmt.Errorf("%q is not a known workflow label", from)
	}
	if !IsWorkflowLabel(to) {
		return fmt.Errorf("%q is not a known workflow label", to)
	}
	if !ValidTransition(from, to) {
		return fmt.Errorf("invalid label transition %q -> %q", from, to)
	}
	return nil
}
