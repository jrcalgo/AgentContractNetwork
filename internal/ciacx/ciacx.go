package ciacx

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Result is a normalized wrapper around ciac CLI output.
type Result struct {
	Command    string          `json:"command"`
	Success    bool            `json:"success"`
	Raw        json.RawMessage `json:"raw,omitempty"`
	Stdout     string          `json:"stdout,omitempty"`
	Stderr     string          `json:"stderr,omitempty"`
	ExitCode   int             `json:"exit_code"`
	Digest     string          `json:"digest"`
	DurationMs int64           `json:"duration_ms"`
	Version    string          `json:"version"`
}

// Client runs ciac commands.
type Client struct {
	Bin string
	Dir string
}

func (c Client) bin() string {
	if c.Bin != "" {
		return c.Bin
	}
	return "ciac"
}

// Available reports whether ciac is on PATH.
func (c Client) Available() bool {
	_, err := exec.LookPath(c.bin())
	return err == nil
}

// Version returns ciac version string.
func (c Client) Version() string {
	out, err := exec.Command(c.bin(), "version").CombinedOutput()
	if err != nil {
		out, err = exec.Command(c.bin(), "--version").CombinedOutput()
		if err != nil {
			return ""
		}
	}
	return strings.TrimSpace(string(out))
}

func (c Client) run(args ...string) Result {
	start := time.Now()
	cmd := exec.Command(c.bin(), args...)
	cmd.Dir = c.Dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = 1
		}
	}
	out := stdout.Bytes()
	digest := sha256.Sum256(out)
	res := Result{
		Command:    strings.Join(args, " "),
		Success:    code == 0,
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
		ExitCode:   code,
		Digest:     "sha256:" + hex.EncodeToString(digest[:]),
		DurationMs: time.Since(start).Milliseconds(),
		Version:    c.Version(),
	}
	if json.Valid(out) {
		res.Raw = json.RawMessage(append([]byte(nil), out...))
	}
	return res
}

func (c Client) Check(file string) Result {
	return c.run("check", file, "--json")
}
func (c Client) Build(file, target, out string) Result {
	return c.run("build", file, "--target", target, "--out", out, "--json")
}
func (c Client) DiffSemantic(file string) Result {
	return c.run("diff", "--semantic", "--json", file)
}
func (c Client) Verify(file string) Result {
	return c.run("verify", file, "--json")
}
func (c Client) Describe() Result {
	return c.run("describe")
}
func (c Client) Sim(file, scenario, target, out string) Result {
	args := []string{"sim", file}
	if target != "" {
		args = append(args, "--target", target)
	}
	if out != "" {
		args = append(args, "--out", out)
	}
	if scenario != "" {
		args = append(args, "--scenario", scenario)
	}
	args = append(args, "--json")
	res := c.run(args...)
	if !res.Success && strings.Contains(res.Stderr, "unexpected") {
		// fallback without --json
		args = args[:len(args)-1]
		res = c.run(args...)
		// digest from scenario + exit + pass/fail line
		payload := fmt.Sprintf("%s|%d|%s", scenario, res.ExitCode, firstPassFail(res.Stdout+res.Stderr))
		sum := sha256.Sum256([]byte(payload))
		res.Digest = "sha256:" + hex.EncodeToString(sum[:])
	}
	return res
}

func firstPassFail(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if strings.Contains(line, "[PASS]") || strings.Contains(line, "[FAIL]") {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

// ParseSemanticClass extracts Breaking|Additive|Internal from ciac diff JSON or text.
func ParseSemanticClass(res Result) string {
	if len(res.Raw) > 0 {
		var m map[string]any
		if json.Unmarshal(res.Raw, &m) == nil {
			for _, key := range []string{"classification", "class", "semantic"} {
				if v, ok := m[key].(string); ok {
					return normalizeClass(v)
				}
			}
			if entries, ok := m["entries"].([]any); ok {
				worst := "internal"
				for _, e := range entries {
					em, _ := e.(map[string]any)
					if c, ok := em["classification"].(string); ok {
						worst = worse(worst, normalizeClass(c))
					}
				}
				return worst
			}
		}
	}
	s := res.Stdout + res.Stderr
	switch {
	case strings.Contains(s, "Breaking"):
		return "breaking"
	case strings.Contains(s, "Additive"):
		return "additive"
	case strings.Contains(s, "Internal"):
		return "internal"
	default:
		return "additive"
	}
}

func normalizeClass(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "breaking":
		return "breaking"
	case "additive":
		return "additive"
	case "internal":
		return "internal"
	default:
		return "breaking" // unknown => deny-by-default
	}
}

func worse(a, b string) string {
	rank := map[string]int{"internal": 0, "additive": 1, "breaking": 2}
	if rank[b] > rank[a] {
		return b
	}
	return a
}
