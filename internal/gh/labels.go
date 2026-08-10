package gh

import (
	"fmt"
	"net/url"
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
	out, err := apiCall("listing labels", "repos/{owner}/{repo}/labels", "--paginate", "--jq", ".[].name")
	if err != nil {
		return nil, err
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
		if err := upsertLabel(l); err != nil {
			return err
		}
	}
	return nil
}

func upsertLabel(l Label) error {
	_, err := apiCall(fmt.Sprintf("creating label %q", l.Name),
		"repos/{owner}/{repo}/labels",
		"--method", "POST",
		"-f", "name="+l.Name,
		"-f", "color="+l.Color,
		"-f", "description="+l.Description,
	)
	if err == nil {
		return nil
	}
	if !isHTTPStatus(err, "422") {
		return err
	}

	_, err = apiCall(fmt.Sprintf("updating label %q", l.Name),
		"repos/{owner}/{repo}/labels/"+url.PathEscape(l.Name),
		"--method", "PATCH",
		"-f", "color="+l.Color,
		"-f", "description="+l.Description,
	)
	return err
}
