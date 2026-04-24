package fsops_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/fsops"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMatchingPaths_ExactName(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, ".cache"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte("x"), 0644))

	matches, err := fsops.MatchingPaths(dir, []string{`\.cache`})
	require.NoError(t, err)
	require.Len(t, matches, 1)
	assert.Equal(t, filepath.Join(dir, ".cache"), matches[0])
}

func TestMatchingPaths_Regex(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "foo.tmp"), []byte("x"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bar.tmp"), []byte("x"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "keep.go"), []byte("x"), 0644))

	matches, err := fsops.MatchingPaths(dir, []string{`\.tmp$`})
	require.NoError(t, err)
	assert.Len(t, matches, 2)
}

func TestMatchingPaths_NoMatch(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte("x"), 0644))

	matches, err := fsops.MatchingPaths(dir, []string{`\.tmp$`})
	require.NoError(t, err)
	assert.Empty(t, matches)
}

func TestMatchingPaths_InvalidPattern(t *testing.T) {
	dir := t.TempDir()
	_, err := fsops.MatchingPaths(dir, []string{`[invalid`})
	assert.Error(t, err)
}
