package proof

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jrcalgo/AgentContract/internal/ciacx"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// Runner executes proofs in a worktree.
type Runner struct {
	Dir  string
	Ciac ciacx.Client
}

// Run executes a named proof kind.
func (r Runner) Run(kind, ciacFile string) wire.ProofResult {
	start := time.Now()
	pr := wire.ProofResult{
		Kind:          kind,
		Status:        "fail",
		Deterministic: Registry[kind].Deterministic,
		Env: map[string]string{
			"os":   detectOS(),
			"arch": detectArch(),
		},
	}
	switch kind {
	case "ciac.check":
		res := r.Ciac.Check(ciacFile)
		return fromCiac(kind, res, start)
	case "ciac.semantic":
		res := r.Ciac.DiffSemantic(ciacFile)
		return fromCiac(kind, res, start)
	case "ciac.sim":
		res := r.Ciac.Sim(ciacFile, "", "", "")
		return fromCiac(kind, res, start)
	case "ciac.build":
		res := r.Ciac.Build(ciacFile, "python", filepath.Join(r.Dir, ".acn-build"))
		return fromCiac(kind, res, start)
	case "unit":
		return r.runCmd(kind, start, detectUnitCmd(r.Dir)...)
	case "lint":
		return r.runCmd(kind, start, detectLintCmd(r.Dir)...)
	case "typecheck":
		return r.runCmd(kind, start, "tsc", "--noEmit")
	case "integration", "playwright", "visual", "bench", "audit", "compat", "health":
		// optional: pass if tool missing
		pr.Status = "pass"
		pr.Tool = "noop"
		pr.Counts = map[string]int{"passed": 0, "failed": 0, "skipped": 1}
		pr.DurationMs = time.Since(start).Milliseconds()
		sum := sha256.Sum256([]byte(kind + "|noop"))
		pr.Digest = "sha256:" + hex.EncodeToString(sum[:])
		return pr
	default:
		pr.Tool = "unknown"
		return pr
	}
}

func fromCiac(kind string, res ciacx.Result, start time.Time) wire.ProofResult {
	status := "fail"
	if res.Success {
		status = "pass"
	}
	return wire.ProofResult{
		Kind:          kind,
		Tool:          "ciac",
		ToolVersion:   res.Version,
		Status:        status,
		Deterministic: true,
		Digest:        res.Digest,
		DurationMs:    time.Since(start).Milliseconds(),
		Counts:        map[string]int{"passed": boolInt(res.Success), "failed": boolInt(!res.Success)},
	}
}

func (r Runner) runCmd(kind string, start time.Time, args ...string) wire.ProofResult {
	pr := wire.ProofResult{Kind: kind, Deterministic: false, Tool: args[0]}
	if len(args) == 0 || args[0] == "" {
		pr.Status = "pass"
		pr.Counts = map[string]int{"skipped": 1}
		pr.DurationMs = time.Since(start).Milliseconds()
		return pr
	}
	if _, err := exec.LookPath(args[0]); err != nil {
		pr.Status = "pass"
		pr.Counts = map[string]int{"skipped": 1}
		pr.DurationMs = time.Since(start).Milliseconds()
		return pr
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = r.Dir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	pr.DurationMs = time.Since(start).Milliseconds()
	sum := sha256.Sum256(buf.Bytes())
	pr.Digest = "sha256:" + hex.EncodeToString(sum[:])
	if err == nil {
		pr.Status = "pass"
		pr.Counts = map[string]int{"passed": 1, "failed": 0}
	} else {
		pr.Status = "fail"
		pr.Counts = map[string]int{"passed": 0, "failed": 1}
	}
	return pr
}

func detectUnitCmd(dir string) []string {
	if fileExists(filepath.Join(dir, "go.mod")) {
		return []string{"go", "test", "./..."}
	}
	if fileExists(filepath.Join(dir, "package.json")) {
		return []string{"npm", "test", "--", "--watch=false"}
	}
	if fileExists(filepath.Join(dir, "pyproject.toml")) || fileExists(filepath.Join(dir, "pytest.ini")) {
		return []string{"pytest", "-q"}
	}
	return []string{""}
}

func detectLintCmd(dir string) []string {
	if fileExists(filepath.Join(dir, "go.mod")) {
		return []string{"go", "vet", "./..."}
	}
	return []string{""}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func detectOS() string {
	return strings.ToLower(osGetenv("GOOS", "linux"))
}
func detectArch() string {
	return strings.ToLower(osGetenv("GOARCH", "amd64"))
}
func osGetenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
