package supervisor

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

// StartAMQDaemon launches `amq daemon` if available. Returns nil command if amq missing
// (caller may use an already-running NATS or embedded server for tests).
func StartAMQDaemon(ctx context.Context, dataDir string) (*exec.Cmd, error) {
	bin, err := exec.LookPath("amq")
	if err != nil {
		return nil, fmt.Errorf("amq not on PATH: %w", err)
	}
	args := []string{"daemon"}
	if dataDir != "" {
		args = append(args, "--data", dataDir)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	// brief settle
	select {
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		return nil, ctx.Err()
	case <-time.After(500 * time.Millisecond):
	}
	return cmd, nil
}
