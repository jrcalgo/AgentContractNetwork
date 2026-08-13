package proof

import "path/filepath"

func hasGoMod(dir string) bool { return fileExists(filepath.Join(dir, "go.mod")) }

// GoUnitArgs returns go test argv.
func GoUnitArgs() []string { return []string{"go", "test", "./..."} }

// GoVetArgs returns go vet argv.
func GoVetArgs() []string { return []string{"go", "vet", "./..."} }
