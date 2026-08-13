package gitx

import (
	"fmt"
	"net/url"
	"strings"
)

// RemoteURL returns the origin remote URL.
func (r Repo) RemoteURL() (string, error) {
	out, err := r.run("remote", "get-url", "origin")
	if err != nil {
		return "", err
	}
	return out, nil
}

// RootCommit returns the root commit of the current branch.
func (r Repo) RootCommit() (string, error) {
	out, err := r.run("rev-list", "--max-parents=0", "HEAD")
	if err != nil {
		return "", err
	}
	lines := strings.Split(out, "\n")
	if len(lines) == 0 || lines[0] == "" {
		return "", fmt.Errorf("no root commit")
	}
	return lines[0], nil
}

// NormalizeRemote canonicalizes a git remote URL for fence identity.
func NormalizeRemote(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimSuffix(raw, ".git")
	if strings.HasPrefix(raw, "git@") {
		// git@host:path
		rest := strings.TrimPrefix(raw, "git@")
		parts := strings.SplitN(rest, ":", 2)
		if len(parts) == 2 {
			return strings.ToLower(parts[0]) + "/" + strings.TrimPrefix(parts[1], "/")
		}
	}
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		path := strings.TrimPrefix(u.Path, "/")
		path = strings.TrimSuffix(path, ".git")
		return strings.ToLower(u.Host) + "/" + path
	}
	return strings.ToLower(raw)
}
