package acnconfig

// NetworkConfig is the governed network.yaml schema.
type NetworkConfig struct {
	Version       int                       `yaml:"version" json:"version"`
	Network       NetworkSection            `yaml:"network" json:"network"`
	Identity      IdentitySection           `yaml:"identity" json:"identity"`
	Mesh          MeshSection               `yaml:"mesh" json:"mesh"`
	Leadership    LeadershipSection         `yaml:"leadership" json:"leadership"`
	Roles         map[string]RoleConfig     `yaml:"roles" json:"roles"`
	Work          WorkSection               `yaml:"work" json:"work"`
	Quorum        QuorumSection             `yaml:"quorum" json:"quorum"`
	Proofs        ProofsSection             `yaml:"proofs" json:"proofs"`
	Deploy        DeploySection             `yaml:"deploy" json:"deploy"`
	Runtime       RuntimeSection            `yaml:"runtime" json:"runtime"`
	Adapters      AdaptersSection           `yaml:"adapters" json:"adapters"`
	Observability ObservabilitySection      `yaml:"observability" json:"observability"`
}

type NetworkSection struct {
	Name               string        `yaml:"name" json:"name"`
	ID                 string        `yaml:"id" json:"id"`
	EpochLength        Duration `yaml:"epoch_length" json:"epoch_length"`
	ClockSkewTolerance Duration `yaml:"clock_skew_tolerance" json:"clock_skew_tolerance"`
	ProposalTTL        Duration `yaml:"proposal_ttl" json:"proposal_ttl"`
	RefRetention       Duration `yaml:"ref_retention" json:"ref_retention"`
	WorktreeMaxAge     Duration `yaml:"worktree_max_age" json:"worktree_max_age"`
}

type IdentitySection struct {
	Repo             string `yaml:"repo" json:"repo"`
	RepoNormalized   string `yaml:"repo_normalized" json:"repo_normalized"`
	Branch           string `yaml:"branch" json:"branch"`
	RootCommit       string `yaml:"root_commit" json:"root_commit"`
	PolicyPubkey     string `yaml:"policy_pubkey" json:"policy_pubkey"`
	RecoveryPubkey   string `yaml:"recovery_pubkey" json:"recovery_pubkey"`
}

type MeshSection struct {
	Host          string        `yaml:"host" json:"host"`
	ClientPort    int           `yaml:"client_port" json:"client_port"`
	ClusterPort   int           `yaml:"cluster_port" json:"cluster_port"`
	Stream        string        `yaml:"stream" json:"stream"`
	SubjectPrefix string        `yaml:"subject_prefix" json:"subject_prefix"`
	Replicas      int           `yaml:"replicas" json:"replicas"`
	MaxAge        Duration `yaml:"max_age" json:"max_age"`
	MaxBytes      int64         `yaml:"max_bytes" json:"max_bytes"`
	TLS           bool          `yaml:"tls" json:"tls"`
	CAFile        string        `yaml:"ca_file" json:"ca_file"`
	NKeySeedFile  string        `yaml:"nkey_seed_file" json:"nkey_seed_file"`
}

type LeadershipSection struct {
	Mode               string   `yaml:"mode" json:"mode"`
	Ratio              int      `yaml:"ratio" json:"ratio"`
	FixedCount         int      `yaml:"fixed_count" json:"fixed_count"`
	MaxLeaders         int      `yaml:"max_leaders" json:"max_leaders"`
	MinLeaders         int      `yaml:"min_leaders" json:"min_leaders"`
	Domains            []string `yaml:"domains" json:"domains"`
	Collision          string   `yaml:"collision" json:"collision"`
	Term               int      `yaml:"term" json:"term"`
	ChallengeThreshold int      `yaml:"challenge_threshold" json:"challenge_threshold"` // basis points
	ExcludedRoles      []string `yaml:"excluded_roles" json:"excluded_roles"`
}

type RoleConfig struct {
	Count       int      `yaml:"count" json:"count"`
	Claims      []string `yaml:"claims" json:"claims"`
	Proofs      []string `yaml:"proofs" json:"proofs"`
	RequiredFor []string `yaml:"required_for" json:"required_for"`
	CanBlock    bool     `yaml:"can_block" json:"can_block"`
}

type WorkSection struct {
	LeaseTTL           Duration `yaml:"lease_ttl" json:"lease_ttl"`
	LeaseRenewInterval Duration `yaml:"lease_renew_interval" json:"lease_renew_interval"`
	MaxClaimsPerAgent  int           `yaml:"max_claims_per_agent" json:"max_claims_per_agent"`
	ReclaimGrace       Duration `yaml:"reclaim_grace" json:"reclaim_grace"`
}

type QuorumSection struct {
	Internal     ClassQuorum `yaml:"internal" json:"internal"`
	Additive     ClassQuorum `yaml:"additive" json:"additive"`
	Breaking     ClassQuorum `yaml:"breaking" json:"breaking"`
	Constitution ClassQuorum `yaml:"constitution" json:"constitution"`
	RuntimePatch ClassQuorum `yaml:"runtime_patch" json:"runtime_patch"`
	RuntimeMinor ClassQuorum `yaml:"runtime_minor" json:"runtime_minor"`
	RuntimeMajor ClassQuorum `yaml:"runtime_major" json:"runtime_major"`
}

type ClassQuorum struct {
	Attestations        int           `yaml:"attestations" json:"attestations"`
	DistinctKeys        bool          `yaml:"distinct_keys" json:"distinct_keys"`
	ExcludeProposer     bool          `yaml:"exclude_proposer" json:"exclude_proposer"`
	Vote                string        `yaml:"vote" json:"vote"`
	MaxRejectFraction   int           `yaml:"max_reject_fraction" json:"max_reject_fraction"` // basis points
	MigrationRequired   bool          `yaml:"migration_required" json:"migration_required"`
	VoteWindow          Duration `yaml:"vote_window" json:"vote_window"`
	Supermajority       int           `yaml:"supermajority" json:"supermajority"` // basis points
	RecoveryKeyRequired bool          `yaml:"recovery_key_required" json:"recovery_key_required"`
	CanaryRequired      bool          `yaml:"canary_required" json:"canary_required"`
}

type ProofsSection struct {
	RequiredByKind     map[string][]string `yaml:"required_by_kind" json:"required_by_kind"`
	DeterministicKinds []string            `yaml:"deterministic_kinds" json:"deterministic_kinds"`
	TimeoutDefault     Duration       `yaml:"timeout_default" json:"timeout_default"`
}

type DeploySection struct {
	Enabled  bool                    `yaml:"enabled" json:"enabled"`
	Targets  map[string]DeployTarget `yaml:"targets" json:"targets"`
	Rollback RollbackSection         `yaml:"rollback" json:"rollback"`
}

type DeployTarget struct {
	Mode         string        `yaml:"mode" json:"mode"`
	Auto         string        `yaml:"auto" json:"auto"`
	Soak         Duration `yaml:"soak" json:"soak"`
	HealthBudget HealthBudget  `yaml:"health_budget" json:"health_budget"`
}

type HealthBudget struct {
	ErrorRateMaxBP  int           `yaml:"error_rate_max_bp" json:"error_rate_max_bp"`
	P95LatencyMsMax int           `yaml:"p95_latency_ms_max" json:"p95_latency_ms_max"`
	Window          Duration `yaml:"window" json:"window"`
	MinSample       int           `yaml:"min_sample" json:"min_sample"`
}

type RollbackSection struct {
	Automatic          bool          `yaml:"automatic" json:"automatic"`
	MaxAttemptsPerHead int           `yaml:"max_attempts_per_head" json:"max_attempts_per_head"`
	Cooldown           Duration `yaml:"cooldown" json:"cooldown"`
}

type RuntimeSection struct {
	SelfImprovement bool          `yaml:"self_improvement" json:"self_improvement"`
	Channel         string        `yaml:"channel" json:"channel"`
	CanaryRings     []int         `yaml:"canary_rings" json:"canary_rings"`
	Soak            Duration `yaml:"soak" json:"soak"`
	MinSupported    string        `yaml:"min_supported" json:"min_supported"`
	BuildFromSource bool          `yaml:"build_from_source" json:"build_from_source"`
}

type AdaptersSection struct {
	Preference []string          `yaml:"preference" json:"preference"`
	Models     map[string]string `yaml:"models" json:"models"` // adapter name -> model id
	Timeout    Duration          `yaml:"timeout" json:"timeout"`
	Budget     AdapterBudget     `yaml:"budget" json:"budget"`
	Generic    GenericAdapterCfg `yaml:"generic" json:"generic"`
}

type AdapterBudget struct {
	MaxRunsPerHour  int `yaml:"max_runs_per_hour" json:"max_runs_per_hour"`
	MaxTokensPerRun int `yaml:"max_tokens_per_run" json:"max_tokens_per_run"`
}

type GenericAdapterCfg struct {
	Argv []string `yaml:"argv" json:"argv"`
}

type ObservabilitySection struct {
	MetricsPort     int           `yaml:"metrics_port" json:"metrics_port"`
	LogLevel        string        `yaml:"log_level" json:"log_level"`
	ArchiveInterval Duration `yaml:"archive_interval" json:"archive_interval"`
}
