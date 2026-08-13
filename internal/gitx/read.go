package gitx

import (
	"fmt"
	"os/exec"
	"strings"
)

// Repo is a git working tree helper.
type Repo struct {
	Dir string
}

func (r Repo) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.Dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func (r Repo) HeadCommit() (string, error) { return r.run("rev-parse", "HEAD") }
func (r Repo) Branch() (string, error)     { return r.run("rev-parse", "--abbrev-ref", "HEAD") }
func (r Repo) TreeDigest(commit string) (string, error) {
	return r.run("rev-parse", commit+"^{tree}")
}
func (r Repo) IsAncestor(older, newer string) (bool, error) {
	cmd := exec.Command("git", "merge-base", "--is-ancestor", older, newer)
	cmd.Dir = r.Dir
	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	return false, nil
}
func (r Repo) DiffNames(base, head string) ([]string, error) {
	out, err := r.run("diff", "--name-only", base+".."+head)
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}
