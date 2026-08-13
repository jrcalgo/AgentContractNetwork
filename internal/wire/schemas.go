package wire

// Shared body schemas used across the control plane.

type IntentGoal struct {
	GoalID     string   `json:"goal_id"`
	Domain     string   `json:"domain"`
	Title      string   `json:"title"`
	Objective  string   `json:"objective"`
	Acceptance []string `json:"acceptance"`
	Constraints []string `json:"constraints,omitempty"`
	Scenarios  []string `json:"scenarios,omitempty"`
	Priority   int      `json:"priority"`
	Expires    string   `json:"expires"`
	BaseHead   string   `json:"base_head"`
}

type WorkClaim struct {
	Scope       string `json:"scope"`
	GoalID      string `json:"goal_id"`
	Holder      string `json:"holder"`
	LeaseTTLS   int64  `json:"lease_ttl_s"`
	Acquired    string `json:"acquired"`
	KVRevision  uint64 `json:"kv_revision"`
}

type GitRef struct {
	Ref        string `json:"ref"`
	Commit     string `json:"commit"`
	TreeDigest string `json:"tree_digest"`
}

type SemanticInfo struct {
	Tool           string `json:"tool"`
	JSONVersion    int    `json:"json_version"`
	Classification string `json:"classification"`
	EntriesDigest  string `json:"entries_digest"`
	Artifact       string `json:"artifact,omitempty"`
}

type ProofResult struct {
	Kind          string         `json:"kind"`
	Tool          string         `json:"tool"`
	ToolVersion   string         `json:"tool_version"`
	Target        string         `json:"target,omitempty"`
	Status        string         `json:"status"`
	Deterministic bool           `json:"deterministic"`
	Digest        string         `json:"digest,omitempty"`
	Counts        map[string]int `json:"counts,omitempty"`
	DurationMs    int64          `json:"duration_ms"`
	Artifact      string         `json:"artifact,omitempty"`
	Env           map[string]string `json:"env,omitempty"`
}

type Proposal struct {
	ProposalID     string       `json:"proposal_id"`
	GoalID         string       `json:"goal_id"`
	Kind           string       `json:"kind"`
	Class          string       `json:"class"`
	Revision       int          `json:"revision"`
	BaseHead       string       `json:"base_head"`
	BaseCommit     string       `json:"base_commit"`
	Git            GitRef       `json:"git"`
	Scopes         []string     `json:"scopes"`
	Semantic       *SemanticInfo `json:"semantic,omitempty"`
	Proofs         []ProofResult `json:"proofs"`
	RequiresReview []string     `json:"requires_review,omitempty"`
	Migration      string       `json:"migration,omitempty"`
	Summary        string       `json:"summary"`
	Rationale      string       `json:"rationale"`
}

type Attestation struct {
	ProposalID string        `json:"proposal_id"`
	Revision   int           `json:"revision"`
	Attestor   string        `json:"attestor"`
	Runtime    string        `json:"runtime"`
	BaseHead   string        `json:"base_head"`
	Verdict    string        `json:"verdict"`
	Proofs     []ProofResult `json:"proofs"`
	Mismatches []string      `json:"mismatches,omitempty"`
	Notes      string        `json:"notes,omitempty"`
}

type ReviewVerdict struct {
	ProposalID string `json:"proposal_id"`
	Role       string `json:"role"`
	Reviewer   string `json:"reviewer"`
	Verdict    string `json:"verdict"`
	Blocking   bool   `json:"blocking"`
	Findings   []Finding `json:"findings,omitempty"`
}

type Finding struct {
	Severity string `json:"severity"`
	Path     string `json:"path,omitempty"`
	Note     string `json:"note"`
}

type Vote struct {
	ProposalID string         `json:"proposal_id"`
	Voter      string         `json:"voter"`
	Ballot     string         `json:"ballot"`
	Epoch      int64          `json:"epoch"`
	Runtime    string         `json:"runtime"`
	Schema     map[string]int `json:"schema,omitempty"`
	Reason     string         `json:"reason,omitempty"`
}

type Head struct {
	Height      int64          `json:"height"`
	Parent      string         `json:"parent"`
	Head        string         `json:"head"`
	Commit      string         `json:"commit"`
	TreeDigest  string         `json:"tree_digest"`
	IRDigest    string         `json:"ir_digest"`
	ProposalID  string         `json:"proposal_id"`
	GoalID      string         `json:"goal_id"`
	Class       string         `json:"class"`
	Epoch       int64          `json:"epoch"`
	AcceptedAt  string         `json:"accepted_at"`
	Quorum      map[string]any `json:"quorum"`
	Signer      string         `json:"signer"`
}

type Reject struct {
	ProposalID string         `json:"proposal_id"`
	Decision   string         `json:"decision"`
	Code       string         `json:"code"`
	Explain    string         `json:"explain"`
	Evidence   map[string]any `json:"evidence,omitempty"`
	Remedy     string         `json:"remedy,omitempty"`
}

type RuntimeRelease struct {
	Version        string         `json:"version"`
	Channel        string         `json:"channel"`
	GitTag         string         `json:"git_tag"`
	Commit         string         `json:"commit"`
	ArtifactDigest map[string]string `json:"artifact_digest"`
	Schema         map[string]int `json:"schema"`
	MinSupported   string         `json:"min_supported"`
	Migration      string         `json:"migration,omitempty"`
	Rollout        map[string]any `json:"rollout"`
	Signer         string         `json:"signer"`
}

type EpochRegistry struct {
	Epoch      int64            `json:"epoch"`
	ParentHead string           `json:"parent_head"`
	Members    []EpochMember    `json:"members"`
	Leaders    []EpochLeader    `json:"leaders"`
	Quorum     map[string]any   `json:"quorum"`
	OpenedAt   string           `json:"opened_at"`
}

type EpochMember struct {
	Pub     string `json:"pub"`
	Role    string `json:"role"`
	Runtime string `json:"runtime"`
	Name    string `json:"name,omitempty"`
}

type EpochLeader struct {
	Pub    string `json:"pub"`
	Domain string `json:"domain"`
}

type NodeHeartbeat struct {
	Pub        string   `json:"pub"`
	Name       string   `json:"name"`
	Roles      []string `json:"roles"`
	Runtime    string   `json:"runtime"`
	Supports   []string `json:"supports,omitempty"`
	Schema     map[string]int `json:"schema_versions,omitempty"`
}
