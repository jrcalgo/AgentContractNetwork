package policy

import (
	"path/filepath"
	"strings"
)

var governedGlobs = []string{
	"network.yaml",
	"roles/**",
	"spec/**",
	"internal/wire/**",
	"internal/policy/**",
	"internal/updater/kernel.go",
	"internal/fence/**",
	"CONSTITUTION.md",
}

// ClassifyFiles returns the governance class for a changed file set.
func ClassifyFiles(files []string, declaredKind, semanticClass string) string {
	for _, f := range files {
		f = filepath.ToSlash(f)
		for _, g := range governedGlobs {
			if matchGlob(g, f) {
				return "constitution"
			}
		}
	}
	if declaredKind == "runtime" {
		return "runtime_minor" // caller may refine via semver
	}
	if declaredKind == "contract" {
		if semanticClass != "" {
			return semanticClass
		}
		return "additive"
	}
	for _, f := range files {
		f = filepath.ToSlash(f)
		if strings.Contains(f, "migration") || strings.HasSuffix(f, ".sql") {
			return "breaking"
		}
	}
	onlyDocs := true
	for _, f := range files {
		f = filepath.ToSlash(f)
		if strings.HasPrefix(f, "docs/") || strings.HasSuffix(f, ".md") || strings.Contains(f, "/test") {
			continue
		}
		onlyDocs = false
	}
	if onlyDocs {
		return "internal"
	}
	return "additive"
}

func matchGlob(pattern, path string) bool {
	pattern = filepath.ToSlash(pattern)
	if pattern == path {
		return true
	}
	if strings.HasSuffix(pattern, "/**") {
		prefix := strings.TrimSuffix(pattern, "/**")
		return path == prefix || strings.HasPrefix(path, prefix+"/")
	}
	ok, _ := filepath.Match(pattern, path)
	return ok
}
