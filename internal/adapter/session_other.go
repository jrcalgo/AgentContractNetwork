//go:build !linux && !darwin

package adapter

import (
	"io"
	"os/exec"
)

func runStreamed(newCmd func() *exec.Cmd, w io.Writer) (int, error) {
	return runPiped(newCmd(), w)
}

func runPiped(cmd *exec.Cmd, w io.Writer) (int, error) {
	cmd.Stdout = w
	cmd.Stderr = w
	cmd.Stdin = nil
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode(), nil
	}
	return 1, err
}
