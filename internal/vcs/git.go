package vcs

// Git defines the version-control operations pcli needs.
type Git interface {
	Clone(repoURL, destPath string) error
	Pull(repoPath string) error
	IsDirty(repoPath string) (bool, error)
	CurrentBranch(repoPath string) (string, error)
	RemoteURL(repoPath string) (string, error)
}
