package e2e_test

import (
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdd_InsertsIntoConfig(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()
	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
	})

	out, err := runPcli(t, workdir, "add", "file://"+repoPath, "-n", "myapp", "--no-clone")
	require.NoError(t, err, "pcli add failed: %s", out)

	cfgPath := filepath.Join(workdir, "projects.yaml")
	loaded, err := config.Load(cfgPath)
	require.NoError(t, err)

	node, ok := loaded.Projects["myapp"]
	require.True(t, ok, "project must exist in config after add")
	assert.Equal(t, config.KindProject, node.Kind)
	assert.Equal(t, "file://"+repoPath, node.ProjSpec.Repository)
}

func TestAdd_ClonesRepo(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()
	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
	})

	out, err := runPcli(t, workdir, "add", "file://"+repoPath, "-n", "myapp")
	require.NoError(t, err, "pcli add with clone failed: %s", out)

	assert.DirExists(t, filepath.Join(workdir, "myapp", ".git"))
}

func TestAdd_NestedPath_InsertsDirectory(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()
	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
	})

	out, err := runPcli(t, workdir, "add", "file://"+repoPath, "-n", "personal/myapp", "--no-clone")
	require.NoError(t, err, "pcli add nested failed: %s", out)

	cfgPath := filepath.Join(workdir, "projects.yaml")
	loaded, err := config.Load(cfgPath)
	require.NoError(t, err)

	dir, ok := loaded.Projects["personal"]
	require.True(t, ok)
	assert.Equal(t, config.KindDirectory, dir.Kind)
	require.NotNil(t, dir.DirSpec["myapp"])
}

func TestAdd_NestedPath_ClonesIntoCorrectDir(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()
	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
	})

	out, err := runPcli(t, workdir, "add", "file://"+repoPath, "-n", "personal/myapp")
	require.NoError(t, err, "pcli add nested clone failed: %s", out)

	assert.DirExists(t, filepath.Join(workdir, "personal", "myapp", ".git"))
}

func TestAdd_MissingName_Errors(t *testing.T) {
	workdir := t.TempDir()
	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
	})

	_, err := runPcli(t, workdir, "add", "file:///somerepo")
	assert.Error(t, err, "add without -n should fail")
}

func TestAdd_DuplicateProject_Errors(t *testing.T) {
	repoPath := makeRepo(t)
	workdir := t.TempDir()
	makeConfig(t, workdir, &config.Config{
		Global: config.Global{Workdir: workdir},
		Projects: map[string]*config.ProjectNode{
			"myapp": {Kind: config.KindProject},
		},
	})

	_, err := runPcli(t, workdir, "add", "file://"+repoPath, "-n", "myapp", "--no-clone")
	assert.Error(t, err, "adding a duplicate project should fail")
}
