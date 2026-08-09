package handoff

import (
	"fmt"
	"strings"
)

var implementHandoffRequiredSections = []string{
	"## Summary", "## Branch", "## Changes", "## TDD cycles",
	"## Test results", "## Acceptance criteria", "## Suggested review scenarios",
}

func ValidateImplementHandoffComplete(content string) error {
	for _, heading := range implementHandoffRequiredSections {
		if !strings.Contains(content, heading) {
			return fmt.Errorf("missing required section %q", heading)
		}
		body := strings.TrimSpace(section(content, heading))
		if body == "" || body == "..." {
			return fmt.Errorf("%s has no real content", heading)
		}
	}
	return nil
}
