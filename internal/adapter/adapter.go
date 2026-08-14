package adapter

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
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
	Output     io.Writer // non-nil streams the coding agent session (display-only)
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

// Options configures Discover.
type Options struct {
	Preference     []string
	Overrides      map[string]acnconfig.AdapterBinCfg // node.yaml + generic argv
	GovernedModels map[string]string                  // network.yaml adapters.models
	ModelOverride  string                             // --model
}

// Resolution is what was actually selected, for banners, adapter show, and doctor.
type Resolution struct {
	Name        string   `json:"name"`
	Bin         string   `json:"bin"`
	Args        []string `json:"args"`
	Model       string   `json:"model,omitempty"`
	ModelFlag   string   `json:"model_flag,omitempty"`
	ModelSource string   `json:"model_source"` // flag | node | network | default
}

// Adapter runs a CLI coding agent.
type Adapter interface {
	Name() string
	Available() bool
	Version() (string, error)
	Resolution() Resolution
	Run(ctx context.Context, req RunRequest) (RunResult, error)
}

var defaultBins = map[string]acnconfig.AdapterBinCfg{
	// --trust: ACN worktrees are ephemeral and headless; cursor-agent otherwise
	// blocks on an interactive Workspace Trust prompt that we cannot answer.
	"cursor":   {Bin: "cursor-agent", Args: []string{"--print", "--trust"}},
	"claude":   {Bin: "claude", Args: []string{"-p"}},
	"codex":    {Bin: "codex", Args: []string{"exec"}},
	"gemini":   {Bin: "gemini", Args: []string{}},
	"opencode": {Bin: "opencode", Args: []string{"run"}},
}

// Discover returns the first available real CLI adapter from preference order.
// It never returns FakeAdapter; callers that need a scripted agent must construct FakeAdapter explicitly.
func Discover(o Options) (Adapter, error) {
	preference := o.Preference
	if len(preference) == 0 {
		preference = []string{"cursor", "claude", "codex", "gemini", "opencode", "generic"}
	}
	var tried []string
	for _, n := range preference {
		cfg, ok := resolveCfg(n, o.Overrides)
		if !ok {
			tried = append(tried, n+"(unset)")
			continue
		}
		model, modelFlag, source, err := resolveModel(n, o, cfg)
		if err != nil {
			return nil, err
		}
		a := &CLIAdapter{
			name:        n,
			bin:         cfg.Bin,
			args:        append([]string{}, cfg.Args...),
			model:       model,
			modelFlag:   modelFlag,
			modelSource: source,
		}
		desc := fmt.Sprintf("%s=%s", n, cfg.Bin)
		if model != "" {
			desc += fmt.Sprintf("(model=%s)", model)
		}
		tried = append(tried, desc)
		if a.Available() {
			return a, nil
		}
	}
	return nil, fmt.Errorf("E_NO_ADAPTER: no coding agent CLI found (tried: %s); install cursor-agent/claude/codex/gemini/opencode or set node.yaml adapters / network.yaml adapters.generic.argv", strings.Join(tried, ", "))
}

func resolveCfg(name string, overrides map[string]acnconfig.AdapterBinCfg) (acnconfig.AdapterBinCfg, bool) {
	base, ok := defaultBins[name]
	if overrides != nil {
		if o, hit := overrides[name]; hit {
			if o.Bin != "" {
				base.Bin = o.Bin
				ok = true
			}
			if o.Args != nil {
				base.Args = o.Args
			}
			base.Model = o.Model
			base.ModelFlag = o.ModelFlag
			if o.Bin != "" || o.Model != "" || o.ModelFlag != "" || o.Args != nil {
				ok = true
			}
		}
	}
	if !ok || base.Bin == "" {
		// generic / custom with only override bin
		if overrides != nil {
			if o, hit := overrides[name]; hit && o.Bin != "" {
				return o, true
			}
		}
		return acnconfig.AdapterBinCfg{}, false
	}
	return base, true
}

func resolveModel(name string, o Options, node acnconfig.AdapterBinCfg) (model, flag, source string, err error) {
	switch {
	case o.ModelOverride != "":
		model, source = o.ModelOverride, "flag"
	case node.Model != "":
		model, source = node.Model, "node"
	case o.GovernedModels != nil && o.GovernedModels[name] != "":
		model, source = o.GovernedModels[name], "network"
	default:
		return "", "", "default", nil
	}
	flag = node.ModelFlag
	if flag == "" {
		flag = acnconfig.DefaultModelFlags[name]
	}
	if flag == "" {
		return "", "", "", fmt.Errorf(
			"E_ADAPTER_MODEL_FLAG: adapter %q has model %q but no model flag; set node.yaml adapters.%s.model_flag",
			name, model, name)
	}
	return model, flag, source, nil
}

// OverridesFromConfig merges node adapter bins with optional generic argv from network config.
func OverridesFromConfig(node map[string]acnconfig.AdapterBinCfg, generic acnconfig.GenericAdapterCfg) map[string]acnconfig.AdapterBinCfg {
	out := map[string]acnconfig.AdapterBinCfg{}
	for k, v := range node {
		out[k] = v
	}
	if len(generic.Argv) > 0 && generic.Argv[0] != "" {
		g := out["generic"]
		g.Bin = generic.Argv[0]
		g.Args = append([]string{}, generic.Argv[1:]...)
		out["generic"] = g
	}
	return out
}

// CLIAdapter shells out to a coding agent CLI.
type CLIAdapter struct {
	name        string
	bin         string
	args        []string
	model       string
	modelFlag   string
	modelSource string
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
func (c *CLIAdapter) Resolution() Resolution {
	return Resolution{
		Name:        c.name,
		Bin:         c.bin,
		Args:        append([]string{}, c.args...),
		Model:       c.model,
		ModelFlag:   c.modelFlag,
		ModelSource: c.modelSource,
	}
}

// ArgvPreview returns the argv with model flags applied and a prompt placeholder.
func (c *CLIAdapter) ArgvPreview() []string {
	args := append([]string{c.bin}, c.args...)
	if c.model != "" {
		args = append(args, c.modelFlag, c.model)
	}
	args = append(args, "<prompt>")
	return args
}

func (c *CLIAdapter) buildArgs(prompt string) []string {
	args := append([]string{}, c.args...)
	if c.model != "" {
		args = append(args, c.modelFlag, c.model)
	}
	args = append(args, prompt)
	return args
}

func (c *CLIAdapter) Run(ctx context.Context, req RunRequest) (RunResult, error) {
	if req.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout)
		defer cancel()
	}
	args := c.buildArgs(req.Prompt)
	start := time.Now()
	res := RunResult{}

	newCmd := func() *exec.Cmd {
		cmd := exec.CommandContext(ctx, c.bin, args...)
		cmd.Dir = req.Dir
		cmd.Env = scrubEnv(os.Environ())
		return cmd
	}

	if req.Output != nil {
		var buf bytes.Buffer
		w := io.MultiWriter(req.Output, &buf)
		code, err := runStreamed(newCmd, w)
		res.Stdout = buf.String()
		res.ExitCode = code
		res.Duration = time.Since(start)
		res.Changed = listChanged(req.Dir)
		if err != nil && code == 0 {
			res.ExitCode = 1
			res.Stderr = err.Error()
		}
		return res, nil
	}

	cmd := newCmd()
	out, err := cmd.CombinedOutput()
	res.Stdout = string(out)
	res.Duration = time.Since(start)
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

// FakeAdapter is for explicit test/sim use only. Discover never returns it.
type FakeAdapter struct {
	Edits map[string]string // relative path -> content
}

func (f *FakeAdapter) Name() string             { return "fake" }
func (f *FakeAdapter) Available() bool          { return true }
func (f *FakeAdapter) Version() (string, error) { return "fake-1.0.0", nil }
func (f *FakeAdapter) Resolution() Resolution {
	return Resolution{Name: "fake", Bin: "fake", ModelSource: "default"}
}
func (f *FakeAdapter) Run(ctx context.Context, req RunRequest) (RunResult, error) {
	start := time.Now()
	for rel, content := range f.Edits {
		p := filepath.Join(req.Dir, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return RunResult{ExitCode: 1, Stderr: err.Error()}, err
		}
	}
	msg := fmt.Sprintf("fake adapter applied %d edits", len(f.Edits))
	if req.Output != nil {
		_, _ = io.WriteString(req.Output, msg+"\n")
	}
	return RunResult{
		ExitCode: 0,
		Stdout:   msg,
		Changed:  listChanged(req.Dir),
		Duration: time.Since(start),
	}, nil
}
