package vcs_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeBareRepo(t *testing.T) string {
	t.Helper()
	bare := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = bare
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	run("init", "--bare")
	seed := t.TempDir()
	run2 := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	run2(seed, "clone", bare, ".")
	run2(seed, "config", "user.email", "test@test.com")
	run2(seed, "config", "user.name", "Test")
	require.NoError(t, os.WriteFile(filepath.Join(seed, "README.md"), []byte("hello"), 0644))
	run2(seed, "add", ".")
	run2(seed, "commit", "-m", "init")
	run2(seed, "push", "origin", "HEAD:main")
	return bare
}

func TestGoGit_Clone(t *testing.T) {
	bare := makeBareRepo(t)
	dest := filepath.Join(t.TempDir(), "clone")

	g := vcs.NewGoGit()
	require.NoError(t, g.Clone(bare, dest))
	assert.DirExists(t, dest)
	assert.FileExists(t, filepath.Join(dest, "README.md"))
}

func TestGoGit_RemoteURL(t *testing.T) {
	bare := makeBareRepo(t)
	dest := filepath.Join(t.TempDir(), "clone")
	g := vcs.NewGoGit()
	require.NoError(t, g.Clone(bare, dest))

	url, err := g.RemoteURL(dest)
	require.NoError(t, err)
	assert.Equal(t, bare, url)
}

func TestGoGit_CurrentBranch(t *testing.T) {
	bare := makeBareRepo(t)
	dest := filepath.Join(t.TempDir(), "clone")
	g := vcs.NewGoGit()
	require.NoError(t, g.Clone(bare, dest))

	branch, err := g.CurrentBranch(dest)
	require.NoError(t, err)
	assert.Equal(t, "main", branch)
}

func TestGoGit_StatusClean(t *testing.T) {
	bare := makeBareRepo(t)
	dest := filepath.Join(t.TempDir(), "clone")
	g := vcs.NewGoGit()
	require.NoError(t, g.Clone(bare, dest))

	dirty, err := g.IsDirty(dest)
	require.NoError(t, err)
	assert.False(t, dirty)
}

func TestGoGit_StatusDirty(t *testing.T) {
	bare := makeBareRepo(t)
	dest := filepath.Join(t.TempDir(), "clone")
	g := vcs.NewGoGit()
	require.NoError(t, g.Clone(bare, dest))

	require.NoError(t, os.WriteFile(filepath.Join(dest, "new.txt"), []byte("x"), 0644))

	dirty, err := g.IsDirty(dest)
	require.NoError(t, err)
	assert.True(t, dirty)
}

func TestIsSSHURL(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"git@github.com:user/repo.git", true},
		{"ssh://git@github.com/user/repo.git", true},
		{"https://github.com/user/repo.git", false},
		{"/local/path/to/repo", false},
		{"file:///local/path", false},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, vcs.IsSSHURL(c.url), "url=%s", c.url)
	}
}

func TestGoGit_Clone_SSHURLInvokesSystemGit(t *testing.T) {
	// Prepend a fake git binary to PATH that records it was invoked
	fakeDir := t.TempDir()
	fakeGit := filepath.Join(fakeDir, "git")
	// Fake git: on "clone" it creates the destination directory to simulate success
	script := "#!/bin/sh\nif [ \"$1\" = \"clone\" ]; then mkdir -p \"$3\"; fi\n"
	require.NoError(t, os.WriteFile(fakeGit, []byte(script), 0755))
	t.Setenv("PATH", fakeDir+":"+os.Getenv("PATH"))

	dest := filepath.Join(t.TempDir(), "repo")
	g := vcs.NewGoGit()
	require.NoError(t, g.Clone("git@github.com:user/repo.git", dest))
	assert.DirExists(t, dest)
}

func TestGoGit_Pull(t *testing.T) {
	bare := makeBareRepo(t)
	dest := filepath.Join(t.TempDir(), "clone")
	g := vcs.NewGoGit()
	require.NoError(t, g.Clone(bare, dest))

	err := g.Pull(dest)
	assert.NoError(t, err)
}
