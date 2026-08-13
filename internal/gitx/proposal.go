package gitx

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CreateProposalCommit stages all changes in dir and creates a commit, returning its sha.
func (r Repo) CreateProposalCommit(message string) (string, error) {
	if _, err := r.run("add", "-A"); err != nil {
		return "", err
	}
	env := append(os.Environ(),
		"GIT_AUTHOR_NAME=acn",
		"GIT_AUTHOR_EMAIL=acn@local",
		"GIT_COMMITTER_NAME=acn",
		"GIT_COMMITTER_EMAIL=acn@local",
	)
	cmd := exec.Command("git", "commit", "--allow-empty", "-m", message)
	cmd.Dir = r.Dir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("commit: %w (%s)", err, string(out))
	}
	return r.HeadCommit()
}

// UpdateRef points ref at commit (force).
func (r Repo) UpdateRef(ref, commit string) error {
	_, err := r.run("update-ref", ref, commit)
	return err
}

// FetchRef fetches a ref into FETCH_HEAD / local ref.
func (r Repo) FetchRef(remote, ref string) error {
	_, err := r.run("fetch", remote, ref+":"+ref)
	return err
}

// WorktreeAdd creates a linked worktree at path for commit.
func (r Repo) WorktreeAdd(path, commit string) error {
	_ = os.RemoveAll(path)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	_, err := r.run("worktree", "add", "--detach", path, commit)
	return err
}

// WorktreeRemove removes a worktree.
func (r Repo) WorktreeRemove(path string) error {
	_, err := r.run("worktree", "remove", "--force", path)
	if err != nil {
		_ = os.RemoveAll(path)
	}
	return nil
}

// AdvanceBranch fast-forwards branch to commit if possible.
func (r Repo) AdvanceBranch(branch, commit string) error {
	cur, err := r.run("rev-parse", branch)
	if err != nil {
		// create branch
		_, err = r.run("branch", branch, commit)
		return err
	}
	ok, err := r.IsAncestor(cur, commit)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("cannot fast-forward %s: %s is not ancestor of %s", branch, cur, commit)
	}
	_, err = r.run("update-ref", "refs/heads/"+branch, commit)
	return err
}

// Tag creates an annotated-like lightweight tag.
func (r Repo) Tag(name, commit string) error {
	_, err := r.run("tag", "-f", name, commit)
	return err
}

// ChangedFiles returns porcelain status paths.
func (r Repo) ChangedFiles() ([]string, error) {
	out, err := r.run("status", "--porcelain")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	var files []string
	for _, line := range strings.Split(out, "\n") {
		if len(line) < 4 {
			continue
		}
		files = append(files, strings.TrimSpace(line[3:]))
	}
	return files, nil
}
