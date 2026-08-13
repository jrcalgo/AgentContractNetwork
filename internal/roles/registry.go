package roles

import (
	"os"
	"path/filepath"
	"strings"
)

// BuiltinNames lists default role files.
var BuiltinNames = []string{
	"architect", "backend", "frontend", "security", "performance",
	"test", "deploy", "incident", "docs", "historian",
}

// LoadDir loads all *.yaml role bundles from dir.
func LoadDir(dir string) (map[string]*Bundle, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[string]*Bundle{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		b, err := LoadBundle(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out[b.Role] = b
	}
	return out, nil
}
