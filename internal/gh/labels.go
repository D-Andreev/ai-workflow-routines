package gh

import (
	"fmt"
	"os/exec"
	"strings"
)

type Label struct {
	Name        string
	Description string
	Color       string
}

var WorkflowLabels = []Label{
	{"workflow:start", "Start clarify routine", "BFD4F2"},               // soft blue
	{"workflow:clarify", "Clarify in progress", "FBCA04"},               // amber
	{"workflow:implement", "Start implement routine", "1D76DB"},         // blue
	{"workflow:review", "Start AI review routine", "5319E7"},            // purple
	{"workflow:human-review", "Human PR review (no routine)", "D93F0B"}, // orange-red
	{"workflow:done", "Workflow complete", "0E8A16"},                    // green
}

func MissingLabels() ([]string, error) {
	out, err := exec.Command("gh", "label", "list", "--json", "name", "--jq", ".[].name").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("listing labels: %w: %s", err, strings.TrimSpace(string(out)))
	}

	existing := make(map[string]bool)
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			existing[line] = true
		}
	}

	var missing []string
	for _, l := range WorkflowLabels {
		if !existing[l.Name] {
			missing = append(missing, l.Name)
		}
	}
	return missing, nil
}

func CreateLabels() error {
	for _, l := range WorkflowLabels {
		cmd := exec.Command("gh", "label", "create", l.Name,
			"--description", l.Description,
			"--color", l.Color,
			"--force",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("creating label %q: %w: %s", l.Name, err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}
