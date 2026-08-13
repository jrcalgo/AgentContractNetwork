package fence

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Identity is the binding tuple for a network node.
type Identity struct {
	RepoNormalized string
	Branch         string
	RootCommit     string
	NetworkName    string
	NetworkID      string
}

// NormalizeRemote folds git remote URLs to host/org/repo form.
func NormalizeRemote(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimSuffix(s, "/")
	s = strings.TrimSuffix(s, ".git")

	// scp-style git@host:path
	if strings.Contains(s, "@") && strings.Contains(s, ":") && !strings.Contains(s, "://") {
		// git@github.com:org/repo
		parts := strings.SplitN(s, "@", 2)
		rest := parts[len(parts)-1]
		hostPath := strings.SplitN(rest, ":", 2)
		if len(hostPath) != 2 {
			return "", fmt.Errorf("invalid scp-style remote: %s", raw)
		}
		host := strings.ToLower(hostPath[0])
		path := collapseSlashes(hostPath[1])
		out := host + "/" + path
		if err := validateNormalized(out); err != nil {
			return "", err
		}
		return out, nil
	}

	if strings.Contains(s, "://") {
		u, err := url.Parse(s)
		if err != nil {
			return "", err
		}
		host := strings.ToLower(u.Hostname())
		path := strings.TrimPrefix(u.Path, "/")
		path = collapseSlashes(path)
		out := host + "/" + path
		if err := validateNormalized(out); err != nil {
			return "", err
		}
		return out, nil
	}

	// already host/path?
	out := collapseSlashes(s)
	// lowercase host portion
	if i := strings.IndexByte(out, '/'); i > 0 {
		out = strings.ToLower(out[:i]) + out[i:]
	}
	if err := validateNormalized(out); err != nil {
		return "", err
	}
	return out, nil
}

func collapseSlashes(s string) string {
	for strings.Contains(s, "//") {
		s = strings.ReplaceAll(s, "//", "/")
	}
	return strings.Trim(s, "/")
}

func validateNormalized(s string) error {
	parts := strings.Split(s, "/")
	if len(parts) < 3 {
		return fmt.Errorf("normalized remote needs host/org/repo, got %q", s)
	}
	return nil
}

// ComputeNetworkID derives network_id from the identity tuple.
func ComputeNetworkID(repoNorm, branch, rootCommit, networkName string) string {
	h := sha256.New()
	_, _ = h.Write([]byte("acn.v1"))
	_, _ = h.Write([]byte(repoNorm))
	_, _ = h.Write([]byte(branch))
	_, _ = h.Write([]byte(rootCommit))
	_, _ = h.Write([]byte(networkName))
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

// DeriveFromDir inspects a git working tree and builds an Identity.
func DeriveFromDir(dir, networkName string) (*Identity, error) {
	if isShallow(dir) {
		return nil, fmt.Errorf("shallow clone; refuse to derive identity")
	}
	branch, err := gitOne(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return nil, err
	}
	if branch == "HEAD" {
		return nil, fmt.Errorf("detached HEAD; refuse to derive identity")
	}
	remote, err := gitOne(dir, "config", "--get", "remote.origin.url")
	if err != nil || remote == "" {
		return nil, fmt.Errorf("missing remote.origin.url")
	}
	norm, err := NormalizeRemote(remote)
	if err != nil {
		return nil, err
	}
	root, err := gitOne(dir, "rev-list", "--max-parents=0", "HEAD")
	if err != nil || root == "" {
		return nil, fmt.Errorf("cannot determine root commit")
	}
	if i := strings.IndexByte(root, '\n'); i >= 0 {
		root = root[:i]
	}
	id := &Identity{
		RepoNormalized: norm,
		Branch:         branch,
		RootCommit:     root,
		NetworkName:    networkName,
	}
	id.NetworkID = ComputeNetworkID(norm, branch, root, networkName)
	return id, nil
}

func isShallow(dir string) bool {
	root, err := gitOne(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return false
	}
	if _, err := os.Stat(filepath.Join(root, ".git", "shallow")); err == nil {
		return true
	}
	v, _ := gitOne(dir, "rev-parse", "--is-shallow-repository")
	return v == "true"
}

func gitOne(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
