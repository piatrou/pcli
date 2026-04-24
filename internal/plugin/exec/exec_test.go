package exec_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	pluginexec "github.com/piatrou/pcli/internal/plugin/exec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeFakePlugin(t *testing.T, dir, name, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("exec plugin tests require a POSIX shell")
	}
	path := filepath.Join(dir, "pcli-"+name)
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0755))
	return path
}

func TestDiscover_FindsOnPath(t *testing.T) {
	dir := t.TempDir()
	writeFakePlugin(t, dir, "myplugin", `
if [ "$1" = "describe" ]; then
  echo '{"hooks":["AfterSync"]}'
fi
`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	p, err := pluginexec.Discover("myplugin")
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, "myplugin", p.Name())
	assert.Equal(t, []plugin.Hook{plugin.HookAfterSync}, p.Hooks())
}

func TestDiscover_NotFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	p, err := pluginexec.Discover("nonexistent")
	require.NoError(t, err)
	assert.Nil(t, p, "should return nil when plugin not found")
}

func TestExecPlugin_Execute_Success(t *testing.T) {
	dir := t.TempDir()
	writeFakePlugin(t, dir, "myplugin", `
if [ "$1" = "describe" ]; then
  echo '{"hooks":["AfterSync"]}'
elif [ "$1" = "execute" ]; then
  echo '{"error":""}'
fi
`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	p, err := pluginexec.Discover("myplugin")
	require.NoError(t, err)
	require.NotNil(t, p)

	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
	}
	assert.NoError(t, p.Execute(ctx))
}

func TestExecPlugin_Execute_ReturnsError(t *testing.T) {
	dir := t.TempDir()
	writeFakePlugin(t, dir, "errplugin", `
if [ "$1" = "describe" ]; then
  echo '{"hooks":["AfterSync"]}'
elif [ "$1" = "execute" ]; then
  echo '{"error":"something went wrong"}'
fi
`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	p, err := pluginexec.Discover("errplugin")
	require.NoError(t, err)
	require.NotNil(t, p)

	ctx := &plugin.HookContext{Ctx: context.Background(), Hook: plugin.HookAfterSync, Command: "sync"}
	err = p.Execute(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "something went wrong")
}

func TestExecPlugin_JSONInput(t *testing.T) {
	dir := t.TempDir()
	capture := filepath.Join(dir, "input.json")
	writeFakePlugin(t, dir, "captureplugin", `
if [ "$1" = "describe" ]; then
  echo '{"hooks":["AfterSync"]}'
elif [ "$1" = "execute" ]; then
  cat > `+capture+`
  echo '{"error":""}'
fi
`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	p, err := pluginexec.Discover("captureplugin")
	require.NoError(t, err)
	require.NotNil(t, p)

	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		DryRun:  true,
	}
	require.NoError(t, p.Execute(ctx))

	data, err := os.ReadFile(capture)
	require.NoError(t, err)
	var payload plugin.HookContextJSON
	require.NoError(t, json.Unmarshal(data, &payload))
	assert.Equal(t, "AfterSync", payload.Hook)
	assert.True(t, payload.DryRun)
}
