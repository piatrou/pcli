package project

import (
	"fmt"
	"regexp"
)

// Filter returns the subset of projects whose Name matches any of the given
// regex patterns (OR semantics). Returns all projects when patterns is empty.
func Filter(projects []*ResolvedProject, patterns []string) ([]*ResolvedProject, error) {
	if len(patterns) == 0 {
		return projects, nil
	}
	compiled := make([]*regexp.Regexp, len(patterns))
	for i, p := range patterns {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("invalid filter pattern %q: %w", p, err)
		}
		compiled[i] = re
	}

	var result []*ResolvedProject
	for _, proj := range projects {
		for _, re := range compiled {
			if re.MatchString(proj.Name) {
				result = append(result, proj)
				break
			}
		}
	}
	return result, nil
}
