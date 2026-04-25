# VCS

## Interface

```go
// internal/vcs/git.go

type Git interface {
    Clone(repoURL, destPath string) error
    Pull(repoPath string) error
    IsDirty(repoPath string) (bool, error)
    CurrentBranch(repoPath string) (string, error)
    RemoteURL(repoPath string) (string, error)
}
```

The interface is defined so tests can inject a fake implementation without
touching the filesystem or network.

## goGit implementation

`vcs.NewGoGit()` returns the only production implementation. It has no state.

| Method | Backend |
|--------|---------|
| `Clone` (HTTPS / local) | `go-git/v5` PlainClone |
| `Clone` (SSH) | `exec.Command("git", "clone", ...)` |
| `Pull` | `go-git/v5` Worktree.Pull |
| `IsDirty` | `go-git/v5` Worktree.Status().IsClean() |
| `CurrentBranch` | `go-git/v5` Head → Name().Short() |
| `RemoteURL` | `go-git/v5` Remote("origin").Config().URLs[0] |

## SSH delegation

Any URL beginning with `git@` or `ssh://` is treated as SSH and delegated to
the system `git` binary via `exec.Command`. The child process inherits the
parent's environment, including `SSH_AUTH_SOCK` and `HOME`, so the user's SSH
agent and `~/.ssh/config` work as expected.

```go
func IsSSHURL(url string) bool {
    return strings.HasPrefix(url, "git@") || strings.HasPrefix(url, "ssh://")
}
```

`IsSSHURL` is exported so tests can assert on it independently.

**Why not go-git for SSH?** go-git's SSH transport does strict host-key
verification using its own known-hosts logic and does not integrate with the
system SSH agent. This caused `knownhosts: key mismatch` failures on
github.com after a key rotation. Delegating to the system `git` binary avoids
all of these issues.

## Pull behaviour

`Pull` silently returns nil for `git.NoErrAlreadyUpToDate`. Callers treat any
other error as a real failure. The runner's `UpdateProject` distinguishes
"pulled" from "already up to date" based on the returned `updated bool`, not
on the error.

## Testing

Unit tests in `internal/vcs/gogit_test.go` use real temporary git repos
created with `git init --bare` + `git clone` via `exec.Command`. No mocking.

For runner-level tests, `internal/runner/sync_test.go` defines a `FakeGit`
struct that records calls (`cloned`, `pulled`, etc.) and returns controlled
errors. This lets runner logic be tested without any filesystem git state.
