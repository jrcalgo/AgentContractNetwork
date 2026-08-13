package doctor

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jrcalgo/AgentContract/internal/version"
)

// Report is the machine-readable doctor output.
type Report struct {
	JSONVersion int              `json:"json_version"`
	Command     string           `json:"command"`
	Success     bool             `json:"success"`
	Version     string           `json:"version"`
	Git         GitInfo          `json:"git"`
	Tools       ToolsInfo        `json:"tools"`
	Adapters    []AdapterInfo    `json:"adapters"`
	Selected    *SelectedAdapter `json:"selected,omitempty"`
	Warnings    []string         `json:"warnings"`
	Errors      []string         `json:"errors"`
}

// SelectedAdapter is the resolved coding agent when network+node configs are available.
type SelectedAdapter struct {
	Name        string `json:"name"`
	Bin         string `json:"bin"`
	Model       string `json:"model,omitempty"`
	ModelSource string `json:"model_source,omitempty"`
	Attach      string `json:"attach"` // quiet | attached
}

type GitInfo struct {
	Present    bool   `json:"present"`
	Root       string `json:"root,omitempty"`
	Remote     string `json:"remote,omitempty"`
	Branch     string `json:"branch,omitempty"`
	RootCommit string `json:"root_commit,omitempty"`
	Shallow    bool   `json:"shallow"`
	Detached   bool   `json:"detached"`
}

type ToolsInfo struct {
	Go     string `json:"go,omitempty"`
	Ciac   string `json:"ciac,omitempty"`
	Amq    string `json:"amq,omitempty"`
	GitBin string `json:"git,omitempty"`
}

type AdapterInfo struct {
	Name      string `json:"name"`
	Bin       string `json:"bin"`
	Available bool   `json:"available"`
	Version   string `json:"version,omitempty"`
}

// Run inspects the environment in dir (usually cwd).
func Run(dir string) Report {
	r := Report{
		JSONVersion: 1,
		Command:     "doctor",
		Version:     version.Version,
		Success:     true,
	}

	r.Git = inspectGit(dir)
	if !r.Git.Present {
		r.Warnings = append(r.Warnings, "not inside a git repository")
	}
	if r.Git.Shallow {
		r.Errors = append(r.Errors, "shallow clone detected; acn join requires full history")
		r.Success = false
	}
	if r.Git.Detached {
		r.Warnings = append(r.Warnings, "detached HEAD; fence will halt if a network is started")
	}

	r.Tools.Go = toolVersion("go", "version")
	r.Tools.GitBin = toolVersion("git", "version")
	r.Tools.Ciac = toolVersion("ciac", "version")
	if r.Tools.Ciac == "" {
		r.Warnings = append(r.Warnings, "ciac not found on PATH")
	}
	r.Tools.Amq = toolVersion("amq", "version")
	if r.Tools.Amq == "" {
		// also try agent-mq binary name variants
		r.Tools.Amq = toolVersion("agent-mq", "version")
	}
	if r.Tools.Amq == "" {
		r.Warnings = append(r.Warnings, "amq not found on PATH (embedded NATS will be used for local/dev)")
	}

	adapters := []struct{ name, bin string }{
		{"cursor", "cursor-agent"},
		{"claude", "claude"},
		{"codex", "codex"},
		{"gemini", "gemini"},
		{"opencode", "opencode"},
	}
	anyAdapter := false
	for _, a := range adapters {
		info := AdapterInfo{Name: a.name, Bin: a.bin}
		path, err := exec.LookPath(a.bin)
		if err == nil {
			info.Available = true
			info.Version = strings.TrimSpace(firstLine(toolVersion(path, "--version")))
			anyAdapter = true
		}
		r.Adapters = append(r.Adapters, info)
	}
	if !anyAdapter {
		r.Errors = append(r.Errors, "E_NO_ADAPTER: no coding agent CLI found on PATH; install cursor-agent, claude, codex, gemini, or opencode (or configure node.yaml adapters / network.yaml adapters.generic.argv)")
		r.Success = false
	}

	return r
}

func inspectGit(dir string) GitInfo {
	info := GitInfo{}
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return info
	}
	info.Present = true
	info.Root = strings.TrimSpace(string(out))

	info.Remote = gitOne(dir, "config", "--get", "remote.origin.url")
	branch := gitOne(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if branch == "HEAD" {
		info.Detached = true
	} else {
		info.Branch = branch
	}
	info.RootCommit = gitOne(dir, "rev-list", "--max-parents=0", "HEAD")
	if strings.Contains(info.RootCommit, "\n") {
		// multiple roots; take first
		info.RootCommit = strings.Split(info.RootCommit, "\n")[0]
	}
	if _, err := os.Stat(filepath.Join(info.Root, ".git", "shallow")); err == nil {
		info.Shallow = true
	}
	// also check for shallow via rev-parse
	if gitOne(dir, "rev-parse", "--is-shallow-repository") == "true" {
		info.Shallow = true
	}
	return info
}

func gitOne(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func toolVersion(bin string, args ...string) string {
	path, err := exec.LookPath(bin)
	if err != nil {
		// allow absolute path
		if _, err2 := os.Stat(bin); err2 != nil {
			return ""
		}
		path = bin
	}
	cmd := exec.Command(path, args...)
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return path // present but no version output
	}
	return strings.TrimSpace(string(out))
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// FormatHuman renders a report for stderr/stdout human mode.
func FormatHuman(r Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "acn doctor (version %s)\n", r.Version)
	fmt.Fprintf(&b, "git: present=%v root=%s branch=%s remote=%s root_commit=%s shallow=%v detached=%v\n",
		r.Git.Present, r.Git.Root, r.Git.Branch, r.Git.Remote, short(r.Git.RootCommit), r.Git.Shallow, r.Git.Detached)
	fmt.Fprintf(&b, "tools: go=%q ciac=%q amq=%q git=%q\n",
		firstLine(r.Tools.Go), firstLine(r.Tools.Ciac), firstLine(r.Tools.Amq), firstLine(r.Tools.GitBin))
	fmt.Fprintf(&b, "adapters:\n")
	for _, a := range r.Adapters {
		fmt.Fprintf(&b, "  - %s (%s): available=%v %s\n", a.Name, a.Bin, a.Available, a.Version)
	}
	if r.Selected != nil {
		model := "(cli default)"
		if r.Selected.Model != "" {
			model = fmt.Sprintf("%s (%s)", r.Selected.Model, r.Selected.ModelSource)
		}
		fmt.Fprintf(&b, "selected: %s bin=%s model=%s attach=%s\n",
			r.Selected.Name, r.Selected.Bin, model, r.Selected.Attach)
	}
	for _, w := range r.Warnings {
		fmt.Fprintf(&b, "warning: %s\n", w)
	}
	for _, e := range r.Errors {
		fmt.Fprintf(&b, "error: %s\n", e)
	}
	if r.Success {
		fmt.Fprintf(&b, "status: ok\n")
	} else {
		fmt.Fprintf(&b, "status: failed\n")
	}
	return b.String()
}

// FormatJSON renders the report as one JSON document.
func FormatJSON(r Report) ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

func short(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}
