package bootstrap

import (
	"os"
	"path/filepath"
)

func WriteProjectFiles(root string) error {
	learningsDir := filepath.Join(root, "workflow", "learnings")
	if err := os.MkdirAll(learningsDir, 0o755); err != nil {
		return err
	}

	if err := writeIfMissing(filepath.Join(learningsDir, "gotchas.md"), GotchasMD); err != nil {
		return err
	}
	if err := writeIfMissing(filepath.Join(root, "workflow", "PROJECT.md"), ProjectMD); err != nil {
		return err
	}
	return nil
}

func MissingProjectFiles(root string) []string {
	var missing []string
	for _, rel := range []string{
		filepath.Join("workflow", "PROJECT.md"),
		filepath.Join("workflow", "learnings", "gotchas.md"),
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); os.IsNotExist(err) {
			missing = append(missing, rel)
		}
	}
	return missing
}

func writeIfMissing(path, content string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
