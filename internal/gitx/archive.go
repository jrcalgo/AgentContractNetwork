package gitx

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ArchiveLog writes a governance log snapshot under .acn/archive and commits it on a side ref.
func (r Repo) ArchiveLog(payload []byte, label string) (string, error) {
	dir := filepath.Join(r.Dir, ".acn", "archive")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%s-%s.jsonl", time.Now().UTC().Format("20060102T150405"), label)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		return "", err
	}
	rel := filepath.ToSlash(filepath.Join(".acn", "archive", name))
	if _, err := r.run("add", rel); err != nil {
		return "", err
	}
	msg := "acn: archive governance log " + label
	commit, err := r.CreateProposalCommit(msg)
	if err != nil {
		return "", err
	}
	ref := "refs/acn/archive/" + label
	if err := r.UpdateRef(ref, commit); err != nil {
		return "", err
	}
	return commit, nil
}
