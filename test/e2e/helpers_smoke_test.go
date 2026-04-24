package e2e_test

import (
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHelpers_MakeRepo(t *testing.T) {
	path := makeRepo(t)
	assert.DirExists(t, filepath.Join(path, ".git"))
}

func TestHelpers_RunPcli_Help(t *testing.T) {
	dir := t.TempDir()
	makeConfig(t, dir, &config.Config{
		Global: config.Global{Workdir: dir},
	})
	out, err := runPcli(t, dir, "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "pcli")
}

func TestHelpers_FormatConfig(t *testing.T) {
	cfg := &config.Config{
		Global: config.Global{Workdir: "~/projects"},
	}
	out := formatConfig(t, cfg)
	assert.Contains(t, out, "workdir")
}
