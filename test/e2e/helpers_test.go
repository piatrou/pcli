package e2e_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

var pclibin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "pcli-e2e-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e: MkdirTemp:", err)
		os.Exit(1)
	}
	defer os.RemoveAll(dir)

	bin := filepath.Join(dir, "pcli")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}

	_, thisFile, _, _ := runtime.Caller(0)
	repoRoot := filepath.Join(filepath.Dir(thisFile), "..", "..")
	cmdPath := filepath.Join(repoRoot, "cmd", "pcli")

	build := exec.Command("go", "build", "-o", bin, cmdPath)
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "e2e: build failed: %s\n%s\n", err, out)
		os.Exit(1)
	}
	pclibin = bin

	os.Exit(m.Run())
}

// makeRepo creates a local git repository with one commit and returns its path.
// The repo can be used as a clone source via file:// URL.
func makeRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	require.NoError(t, err)

	wt, err := repo.Worktree()
	require.NoError(t, err)

	readmePath := filepath.Join(dir, "README.md")
	require.NoError(t, os.WriteFile(readmePath, []byte("# test repo\n"), 0644))

	_, err = wt.Add("README.md")
	require.NoError(t, err)

	_, err = wt.Commit("init", &git.CommitOptions{
		Author: &object.Signature{
			Name:  "test",
			Email: "test@example.com",
			When:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		},
	})
	require.NoError(t, err)
	return dir
}

// makeConfig writes a projects.yaml into workdir.
func makeConfig(t *testing.T, workdir string, cfg *config.Config) {
	t.Helper()
	cfgPath := filepath.Join(workdir, "projects.yaml")
	require.NoError(t, config.Write(cfg, cfgPath))
}

// runPcli executes the pcli binary in workdir with the given args.
// Returns combined stdout+stderr output and the error (nil on exit 0).
func runPcli(t *testing.T, workdir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(pclibin, args...)
	cmd.Dir = workdir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// formatConfig serializes cfg to a YAML string for test assertions.
func formatConfig(t *testing.T, cfg *config.Config) string {
	t.Helper()
	data, err := yaml.Marshal(cfg)
	require.NoError(t, err)
	return string(data)
}
