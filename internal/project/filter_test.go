package project_test

import (
	"testing"

	"github.com/piatrou/pcli/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func projects(names ...string) []*project.ResolvedProject {
	result := make([]*project.ResolvedProject, len(names))
	for i, n := range names {
		result[i] = &project.ResolvedProject{Name: n}
	}
	return result
}

func TestFilter_NoPatterns(t *testing.T) {
	all := projects("myapp", "libs/utils", "libs/core")
	got, err := project.Filter(all, nil)
	require.NoError(t, err)
	assert.Equal(t, all, got)
}

func TestFilter_ExactName(t *testing.T) {
	all := projects("myapp", "libs/utils")
	got, err := project.Filter(all, []string{"myapp"})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "myapp", got[0].Name)
}

func TestFilter_RegexPattern(t *testing.T) {
	all := projects("myapp", "libs/utils", "libs/core")
	got, err := project.Filter(all, []string{"^libs/"})
	require.NoError(t, err)
	assert.Len(t, got, 2)
}

func TestFilter_MultiplePatterns_OR(t *testing.T) {
	all := projects("myapp", "libs/utils", "libs/core", "tools/linter")
	got, err := project.Filter(all, []string{"myapp", "^tools/"})
	require.NoError(t, err)
	assert.Len(t, got, 2)
}

func TestFilter_NoMatch(t *testing.T) {
	all := projects("myapp", "libs/utils")
	got, err := project.Filter(all, []string{"^nonexistent$"})
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestFilter_InvalidRegex(t *testing.T) {
	all := projects("myapp")
	_, err := project.Filter(all, []string{"[invalid"})
	assert.Error(t, err)
}
