package e2e_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- sync ---

func TestSync_ClonesRepo(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()

	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Repository: "file://" + repoPath,
				},
			},
		},
	})

	out, err := runPcli(t, workdir, "sync")
	require.NoError(t, err, "pcli sync failed: %s", out)
	assert.DirExists(t, filepath.Join(workdir, "myapp", ".git"))
}

func TestSync_LocalOnly_CreatesDir(t *testing.T) {
	workdir := t.TempDir()
	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
		Projects: map[string]*config.ProjectNode{
			"notes": {Kind: config.KindProject},
		},
	})

	out, err := runPcli(t, workdir, "sync")
	require.NoError(t, err, "pcli sync failed: %s", out)
	assert.DirExists(t, filepath.Join(workdir, "notes"))
}

func TestSync_DryRun_DoesNotClone(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()

	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Repository: "file://" + repoPath,
				},
			},
		},
	})

	out, err := runPcli(t, workdir, "sync", "--dry-run")
	require.NoError(t, err, "pcli sync --dry-run failed: %s", out)
	assert.NoDirExists(t, filepath.Join(workdir, "myapp"))
}

// --- update ---

func TestUpdate_AlreadyUpToDate(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()

	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Repository: "file://" + repoPath,
				},
			},
		},
	})

	_, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)

	out, err := runPcli(t, workdir, "update")
	require.NoError(t, err, "pcli update failed: %s", out)
	assert.Contains(t, out, "myapp")
}

func TestUpdate_SkipsDirtyRepo(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()

	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Repository: "file://" + repoPath,
				},
			},
		},
	})

	_, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)

	// Make the cloned repo dirty
	dirtyFile := filepath.Join(workdir, "myapp", "untracked.txt")
	require.NoError(t, os.WriteFile(dirtyFile, []byte("dirty"), 0644))

	out, err := runPcli(t, workdir, "update")
	require.NoError(t, err, "pcli update failed: %s", out)
	assert.Contains(t, out, "Skipped")
	assert.Contains(t, out, "myapp")
}

// --- check ---

func TestCheck_CleanRepo_NoOutput(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()

	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Repository: "file://" + repoPath,
				},
			},
		},
	})

	_, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)

	out, err := runPcli(t, workdir, "check")
	require.NoError(t, err, "pcli check failed: %s", out)
	assert.Empty(t, out, "clean repo should produce no output")
}

func TestCheck_DirtyRepo_PrintsName(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()

	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Repository: "file://" + repoPath,
				},
			},
		},
	})

	_, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)

	dirtyFile := filepath.Join(workdir, "myapp", "untracked.txt")
	require.NoError(t, os.WriteFile(dirtyFile, []byte("dirty"), 0644))

	out, err := runPcli(t, workdir, "check")
	require.NoError(t, err)
	assert.Contains(t, out, "myapp")
}

// --- clean ---

func TestClean_RemovesPatternMatches(t *testing.T) {
	workdir := t.TempDir()

	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Tmp: []string{`^build$`},
				},
			},
		},
	})

	_, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)

	buildDir := filepath.Join(workdir, "myapp", "build")
	require.NoError(t, os.MkdirAll(buildDir, 0755))

	out, err := runPcli(t, workdir, "clean")
	require.NoError(t, err, "pcli clean failed: %s", out)
	assert.NoDirExists(t, buildDir)
}

func TestClean_DryRun_DoesNotRemove(t *testing.T) {
	workdir := t.TempDir()

	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Tmp: []string{`^build$`},
				},
			},
		},
	})

	_, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)

	buildDir := filepath.Join(workdir, "myapp", "build")
	require.NoError(t, os.MkdirAll(buildDir, 0755))

	out, err := runPcli(t, workdir, "clean", "--dry-run")
	require.NoError(t, err, "pcli clean --dry-run failed: %s", out)
	assert.DirExists(t, buildDir, "dry-run must not remove the build dir")
}
