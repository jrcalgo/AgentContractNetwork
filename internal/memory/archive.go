package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/gitx"
)

// Historian periodically archives the governance log into git.
func ArchiveOnce(ctx context.Context, b *bus.Conn, repo gitx.Repo, label string) (string, error) {
	envs, err := Replay(ctx, b, 500)
	if err != nil {
		return "", err
	}
	var lines []byte
	for _, e := range envs {
		row, err := json.Marshal(e)
		if err != nil {
			continue
		}
		lines = append(lines, row...)
		lines = append(lines, '\n')
	}
	if label == "" {
		label = time.Now().UTC().Format("20060102T150405")
	}
	commit, err := repo.ArchiveLog(lines, label)
	if err != nil {
		return "", fmt.Errorf("archive: %w", err)
	}
	return commit, nil
}
