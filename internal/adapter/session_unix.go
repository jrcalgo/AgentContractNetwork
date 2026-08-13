//go:build linux || darwin

package adapter

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/creack/pty"
)

// runStreamed starts cmd attached to a pty, copies pty output to w, returns exit code.
// Stdin is never connected to the child.
func runStreamed(newCmd func() *exec.Cmd, w io.Writer) (int, error) {
	cmd := newCmd()
	ptmx, err := pty.Start(cmd)
	if err != nil {
		return runPiped(newCmd(), w)
	}
	defer func() { _ = ptmx.Close() }()

	if isCharDevice(os.Stdout) {
		if ws, err := pty.GetsizeFull(os.Stdout); err == nil {
			_ = pty.Setsize(ptmx, ws)
		}
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGWINCH)
		go func() {
			for range ch {
				if ws, err := pty.GetsizeFull(os.Stdout); err == nil {
					_ = pty.Setsize(ptmx, ws)
				}
			}
		}()
		defer func() {
			signal.Stop(ch)
			close(ch)
		}()
	}

	_, copyErr := io.Copy(w, ptmx)
	waitErr := cmd.Wait()
	code := 0
	if waitErr != nil {
		if ee, ok := waitErr.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = 1
		}
	}
	// EIO on read at child exit is normal on Linux.
	if copyErr != nil && !errors.Is(copyErr, io.EOF) {
		var pathErr *os.PathError
		if errors.As(copyErr, &pathErr) && errors.Is(pathErr.Err, syscall.EIO) {
			copyErr = nil
		}
	}
	if waitErr != nil && code == 0 {
		return 1, waitErr
	}
	return code, nil
}

func isCharDevice(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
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
