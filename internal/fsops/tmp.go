package fsops

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// MatchingPaths returns direct children of dir whose names match any of the
// given regex patterns (OR-matched against base filename).
func MatchingPaths(dir string, patterns []string) ([]string, error) {
	compiled := make([]*regexp.Regexp, len(patterns))
	for i, p := range patterns {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("invalid tmp pattern %q: %w", p, err)
		}
		compiled[i] = re
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory %s: %w", dir, err)
	}

	var matches []string
	for _, e := range entries {
		for _, re := range compiled {
			if re.MatchString(e.Name()) {
				matches = append(matches, filepath.Join(dir, e.Name()))
				break
			}
		}
	}
	return matches, nil
}
