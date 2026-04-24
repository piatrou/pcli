package config_test

import (
	"os"
	"testing"

	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestProjectNode_Project(t *testing.T) {
	input := `
kind: project
spec:
  repository: https://github.com/piatrou/myapp
  plugins: [venv]
`
	var n config.ProjectNode
	require.NoError(t, yaml.Unmarshal([]byte(input), &n))
	assert.Equal(t, config.KindProject, n.Kind)
	require.NotNil(t, n.ProjSpec)
	assert.Equal(t, "https://github.com/piatrou/myapp", n.ProjSpec.Repository)
	assert.Equal(t, []string{"venv"}, n.ProjSpec.Plugins)
}

func TestProjectNode_ProjectNoSpec(t *testing.T) {
	input := `kind: project`
	var n config.ProjectNode
	require.NoError(t, yaml.Unmarshal([]byte(input), &n))
	assert.Equal(t, config.KindProject, n.Kind)
	assert.Nil(t, n.ProjSpec)
}

func TestProjectNode_DefaultKindIsProject(t *testing.T) {
	input := `spec:
  repository: https://github.com/piatrou/myapp`
	var n config.ProjectNode
	require.NoError(t, yaml.Unmarshal([]byte(input), &n))
	assert.Equal(t, config.KindProject, n.Kind)
	require.NotNil(t, n.ProjSpec)
}

func TestProjectNode_EmptyIsProject(t *testing.T) {
	var n config.ProjectNode
	require.NoError(t, yaml.Unmarshal([]byte(`{}`), &n))
	assert.Equal(t, config.KindProject, n.Kind)
	assert.Nil(t, n.ProjSpec)
}

func TestProjectNode_Directory(t *testing.T) {
	input := `
kind: directory
spec:
  utils:
    kind: project
    spec:
      repository: https://github.com/piatrou/utils
`
	var n config.ProjectNode
	require.NoError(t, yaml.Unmarshal([]byte(input), &n))
	assert.Equal(t, config.KindDirectory, n.Kind)
	require.NotNil(t, n.DirSpec)
	child, ok := n.DirSpec["utils"]
	require.True(t, ok)
	assert.Equal(t, config.KindProject, child.Kind)
	require.NotNil(t, child.ProjSpec)
	assert.Equal(t, "https://github.com/piatrou/utils", child.ProjSpec.Repository)
}

func TestProjectNode_DirectoryNoSpec(t *testing.T) {
	input := `kind: directory`
	var n config.ProjectNode
	require.NoError(t, yaml.Unmarshal([]byte(input), &n))
	assert.Equal(t, config.KindDirectory, n.Kind)
	assert.Nil(t, n.DirSpec)
}

func TestProjectNode_UnknownKind(t *testing.T) {
	var n config.ProjectNode
	assert.Error(t, yaml.Unmarshal([]byte(`kind: unknown`), &n))
}

func TestConfig_Full(t *testing.T) {
	cfg := loadTestdata(t, "full.yaml")
	assert.Equal(t, "~/projects", cfg.Global.Workdir)
	require.NotNil(t, cfg.Global.Project)
	assert.Equal(t, []string{"venv"}, cfg.Global.Project.Plugins)
	assert.Len(t, cfg.Projects, 2)
}

func loadTestdata(t *testing.T, name string) *config.Config {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)
	var cfg config.Config
	require.NoError(t, yaml.Unmarshal(data, &cfg))
	return &cfg
}
