package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func initRepo(t *testing.T) Repo {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	run("git", "init", "-b", "main")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644))
	run("git", "add", ".")
	run("git", "commit", "-m", "init")
	return Repo{Dir: dir}
}

func TestProposalRefAndWorktree(t *testing.T) {
	r := initRepo(t)
	require.NoError(t, os.WriteFile(filepath.Join(r.Dir, "b.txt"), []byte("b"), 0o644))
	sha, err := r.CreateProposalCommit("prop")
	require.NoError(t, err)
	ref := ProposalRef("p_test")
	require.NoError(t, r.UpdateRef(ref, sha))
	tree, err := r.TreeDigest(sha)
	require.NoError(t, err)
	require.NotEmpty(t, tree)

	wt := filepath.Join(t.TempDir(), "wt")
	require.NoError(t, r.WorktreeAdd(wt, sha))
	_, err = os.Stat(filepath.Join(wt, "b.txt"))
	require.NoError(t, err)
	require.NoError(t, r.WorktreeRemove(wt))
}
