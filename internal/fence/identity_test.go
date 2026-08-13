package fence

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeRemote(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"git@github.com:org/repo.git", "github.com/org/repo"},
		{"https://github.com/org/repo", "github.com/org/repo"},
		{"https://github.com/org/repo.git", "github.com/org/repo"},
		{"ssh://git@github.com/org/repo", "github.com/org/repo"},
		{"https://GitHub.com/org/Repo", "github.com/org/Repo"},
	}
	for _, c := range cases {
		got, err := NormalizeRemote(c.in)
		require.NoError(t, err, c.in)
		require.Equal(t, c.want, got, c.in)
	}
}

func TestNormalizeRemoteRejectsShort(t *testing.T) {
	_, err := NormalizeRemote("github.com/onlyone")
	require.Error(t, err)
}

func TestComputeNetworkIDStable(t *testing.T) {
	a := ComputeNetworkID("github.com/org/repo", "main", "abc", "net")
	b := ComputeNetworkID("github.com/org/repo", "main", "abc", "net")
	require.Equal(t, a, b)
	c := ComputeNetworkID("github.com/org/repo", "dev", "abc", "net")
	require.NotEqual(t, a, c)
}

func TestGateHalt(t *testing.T) {
	id := Identity{RepoNormalized: "github.com/o/r", Branch: "main", RootCommit: "x", NetworkName: "n", NetworkID: "sha256:1"}
	g := NewGate(id)
	require.NoError(t, g.Check())
	obs := id
	obs.Branch = "other"
	g.MarkDiverged("branch", &obs)
	require.True(t, g.Halted())
	require.Error(t, g.Check())
}

func TestDeriveFromDir(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	run("git", "init", "-b", "main")
	run("git", "remote", "add", "origin", "git@github.com:org/repo.git")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "f"), []byte("x"), 0o644))
	run("git", "add", "f")
	run("git", "commit", "-m", "init")

	id, err := DeriveFromDir(dir, "testnet")
	require.NoError(t, err)
	require.Equal(t, "github.com/org/repo", id.RepoNormalized)
	require.Equal(t, "main", id.Branch)
	require.NotEmpty(t, id.RootCommit)
	require.Equal(t, ComputeNetworkID(id.RepoNormalized, id.Branch, id.RootCommit, "testnet"), id.NetworkID)
}

func TestDeriveDetachedFails(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	run("git", "init", "-b", "main")
	run("git", "remote", "add", "origin", "https://github.com/org/repo.git")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "f"), []byte("x"), 0o644))
	run("git", "add", "f")
	run("git", "commit", "-m", "init")
	sha, err := gitOne(dir, "rev-parse", "HEAD")
	require.NoError(t, err)
	run("git", "checkout", "--detach", sha)
	_, err = DeriveFromDir(dir, "n")
	require.Error(t, err)
	require.Contains(t, err.Error(), "detached")
}
