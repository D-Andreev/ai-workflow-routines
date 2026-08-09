package git

import (
	"strconv"
	"strings"
)

func FetchCommits(shas ...string) error {
	args := append([]string{"fetch", "origin"}, shas...)
	_, err := run(args...)
	return err
}

func DiffNameOnly(from, to string) ([]string, error) {
	out, err := run("diff", "--name-only", from+"..."+to)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			paths = append(paths, line)
		}
	}
	return paths, nil
}

func CommitsSince(from, to string) (int, error) {
	out, err := run("rev-list", "--count", from+".."+to)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(out))
}
