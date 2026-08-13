package adapter

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// RunRequest is the adapter input.
type RunRequest struct {
	Dir        string
	Prompt     string
	System     string
	AllowTools []string
	DenyTools  []string
	Timeout    time.Duration
	MaxTokens  int
}

// Usage is optional token accounting.
type Usage struct {
	Tokens int
}

// RunResult is the adapter output.
type RunResult struct {
	ExitCode int
	Stdout   string
	Stderr   string
	Changed  []string
	Duration time.Duration
	Usage    Usage
}

// Adapter runs a CLI coding agent.
type Adapter interface {
	Name() string
	Available() bool
	Version() (string, error)
	Run(ctx context.Context, req RunRequest) (RunResult, error)
}

// Discover returns the first available adapter from preference order.
func Discover(preference []string) Adapter {
	reg := map[string]Adapter{
		"cursor":   &CLIAdapter{name: "cursor", bin: "cursor-agent", args: []string{"--print"}},
		"claude":   &CLIAdapter{name: "claude", bin: "claude", args: []string{"-p"}},
		"codex":    &CLIAdapter{name: "codex", bin: "codex", args: []string{"exec"}},
		"gemini":   &CLIAdapter{name: "gemini", bin: "gemini", args: []string{}},
		"opencode": &CLIAdapter{name: "opencode", bin: "opencode", args: []string{"run"}},
	}
	for _, n := range preference {
		if a, ok := reg[n]; ok && a.Available() {
			return a
		}
	}
	return &FakeAdapter{}
}

// CLIAdapter shells out to a coding agent CLI.
type CLIAdapter struct {
	name string
	bin  string
	args []string
}

func (c *CLIAdapter) Name() string { return c.name }
func (c *CLIAdapter) Available() bool {
	_, err := exec.LookPath(c.bin)
	return err == nil
}
func (c *CLIAdapter) Version() (string, error) {
	out, err := exec.Command(c.bin, "--version").CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (c *CLIAdapter) Run(ctx context.Context, req RunRequest) (RunResult, error) {
	if req.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout)
		defer cancel()
	}
	args := append(append([]string{}, c.args...), req.Prompt)
	cmd := exec.CommandContext(ctx, c.bin, args...)
	cmd.Dir = req.Dir
	// scrub sensitive env
	cmd.Env = scrubEnv(os.Environ())
	start := time.Now()
	out, err := cmd.CombinedOutput()
	res := RunResult{
		Stdout:   string(out),
		Duration: time.Since(start),
	}
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			res.ExitCode = ee.ExitCode()
		} else {
			res.ExitCode = 1
			res.Stderr = err.Error()
		}
	}
	res.Changed = listChanged(req.Dir)
	return res, nil
}

func scrubEnv(env []string) []string {
	var out []string
	deny := []string{"ACN_POLICY", "ACN_RECOVERY", "NKEY", "SEED"}
	for _, e := range env {
		skip := false
		for _, d := range deny {
			if strings.Contains(strings.ToUpper(e), d) {
				skip = true
				break
			}
		}
		if !skip {
			out = append(out, e)
		}
	}
	return out
}

func listChanged(dir string) []string {
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	var files []string
	for _, line := range strings.Split(string(out), "\n") {
		if len(line) >= 4 {
			files = append(files, strings.TrimSpace(line[3:]))
		}
	}
	return files
}

// FakeAdapter is used in tests / when no CLI agent is available.
type FakeAdapter struct {
	Edits map[string]string // relative path -> content
}

func (f *FakeAdapter) Name() string                 { return "fake" }
func (f *FakeAdapter) Available() bool              { return true }
func (f *FakeAdapter) Version() (string, error)     { return "fake-1.0.0", nil }
func (f *FakeAdapter) Run(ctx context.Context, req RunRequest) (RunResult, error) {
	start := time.Now()
	for rel, content := range f.Edits {
		p := filepath.Join(req.Dir, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return RunResult{ExitCode: 1, Stderr: err.Error()}, err
		}
	}
	return RunResult{
		ExitCode: 0,
		Stdout:   fmt.Sprintf("fake adapter applied %d edits", len(f.Edits)),
		Changed:  listChanged(req.Dir),
		Duration: time.Since(start),
	}, nil
}
