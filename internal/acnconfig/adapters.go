package acnconfig

// KnownAdapters gates adapters.preference, adapters.models, and node adapter overrides.
var KnownAdapters = map[string]bool{
	"cursor": true, "claude": true, "codex": true,
	"gemini": true, "opencode": true, "generic": true,
}

// DefaultModelFlags is the flag each known CLI uses to select a model.
// "generic" is intentionally absent: it must set model_flag explicitly.
var DefaultModelFlags = map[string]string{
	"cursor": "--model", "claude": "--model", "codex": "--model",
	"gemini": "--model", "opencode": "--model",
}
