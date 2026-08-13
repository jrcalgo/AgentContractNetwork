package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

func init() {
	c := &cobra.Command{
		Use:   "down",
		Short: "Stop a locally supervised acn up process",
		RunE:  runDown,
	}
	c.Flags().Bool("drain", false, "request graceful drain before stop")
	rootCmd.AddCommand(c)
}

func runDown(cmd *cobra.Command, args []string) error {
	pidFile := filepath.Join(homeACN(), "acn.pid")
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return fmt.Errorf("no pid file at %s (start with acn up)", pidFile)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return err
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	if err := proc.Signal(syscall.SIGTERM); err != nil {
		return err
	}
	_ = os.Remove(pidFile)
	if flagJSON {
		return emitJSON("down", true, map[string]any{"pid": pid}, nil)
	}
	fmt.Printf("signaled pid %d\n", pid)
	return nil
}
