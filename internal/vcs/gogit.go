package vcs

import (
	"errors"
	"fmt"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

type goGit struct{}

func NewGoGit() Git { return &goGit{} }

func (g *goGit) Clone(repoURL, destPath string) error {
	_, err := git.PlainClone(destPath, false, &git.CloneOptions{URL: repoURL})
	if err != nil {
		return fmt.Errorf("cloning %s into %s: %w", repoURL, destPath, err)
	}
	return nil
}

func (g *goGit) Pull(repoPath string) error {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return fmt.Errorf("opening repo %s: %w", repoPath, err)
	}
	wt, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("getting worktree: %w", err)
	}
	err = wt.Pull(&git.PullOptions{RemoteName: "origin"})
	if errors.Is(err, git.NoErrAlreadyUpToDate) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("pulling %s: %w", repoPath, err)
	}
	return nil
}

func (g *goGit) IsDirty(repoPath string) (bool, error) {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return false, fmt.Errorf("opening repo %s: %w", repoPath, err)
	}
	wt, err := repo.Worktree()
	if err != nil {
		return false, err
	}
	status, err := wt.Status()
	if err != nil {
		return false, fmt.Errorf("getting status of %s: %w", repoPath, err)
	}
	return !status.IsClean(), nil
}

func (g *goGit) CurrentBranch(repoPath string) (string, error) {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return "", fmt.Errorf("opening repo %s: %w", repoPath, err)
	}
	head, err := repo.Head()
	if err != nil {
		return "", fmt.Errorf("getting HEAD of %s: %w", repoPath, err)
	}
	if !head.Name().IsBranch() {
		return head.Name().String(), nil
	}
	return head.Name().Short(), nil
}

func (g *goGit) RemoteURL(repoPath string) (string, error) {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return "", fmt.Errorf("opening repo %s: %w", repoPath, err)
	}
	remote, err := repo.Remote("origin")
	if err != nil {
		return "", fmt.Errorf("getting remote 'origin' from %s: %w", repoPath, err)
	}
	urls := remote.Config().URLs
	if len(urls) == 0 {
		return "", fmt.Errorf("remote 'origin' in %s has no URLs", repoPath)
	}
	_ = plumbing.NewRemoteReferenceName
	return urls[0], nil
}
