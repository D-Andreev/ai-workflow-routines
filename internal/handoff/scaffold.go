package handoff

import (
	"os"
	"path/filepath"
	"time"
)

func Scaffold(dir string, issueNumber int, issueURL, title, body, baseBranch string, now time.Time) (*State, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	state := NewState(issueNumber, issueURL, title, baseBranch, now)
	if err := state.Save(filepath.Join(dir, "state.json")); err != nil {
		return nil, err
	}

	files := map[string]string{
		"task.md":         InitialTaskMD(issueNumber, title, body),
		"language.md":     InitialLanguageMD(),
		"requirements.md": InitialRequirementsMD(issueNumber, body),
	}
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o644); err != nil {
			return nil, err
		}
	}

	if err := os.WriteFile(filepath.Join(dir, "metrics.jsonl"), []byte{}, 0o644); err != nil {
		return nil, err
	}

	return state, nil
}
