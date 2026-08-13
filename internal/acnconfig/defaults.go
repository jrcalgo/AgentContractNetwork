package acnconfig

import "time"

// Defaults returns a NetworkConfig populated with plan defaults.
func Defaults() NetworkConfig {
	return NetworkConfig{
		Version: 1,
		Network: NetworkSection{
			EpochLength:         Duration(24 * time.Hour),
			ClockSkewTolerance:  Duration(5 * time.Second),
			ProposalTTL:         Duration(4 * time.Hour),
			RefRetention:        30 * Duration(24 * time.Hour),
			WorktreeMaxAge:      Duration(24 * time.Hour),
		},
		Mesh: MeshSection{
			Host:          "127.0.0.1",
			ClientPort:    4222,
			ClusterPort:   6222,
			Stream:        "ACN",
			SubjectPrefix: "acn",
			Replicas:      1,
			MaxAge:        Duration(720 * time.Hour),
			MaxBytes:      2147483648,
			TLS:           true,
			CAFile:        "~/.agent-mq/tls/ca.crt",
			NKeySeedFile:  "~/.agent-mq/nkeys/seed.nk",
		},
		Leadership: LeadershipSection{
			Mode:               "ratio",
			Ratio:              5,
			FixedCount:         1,
			MaxLeaders:         3,
			MinLeaders:         1,
			Domains:            []string{"product", "platform", "ux"},
			Collision:          "council_majority",
			Term:               1,
			ChallengeThreshold: 5000, // basis points: 0.5
			ExcludedRoles:      []string{"security", "performance"},
		},
		Work: WorkSection{
			LeaseTTL:           Duration(30 * time.Minute),
			LeaseRenewInterval: Duration(5 * time.Minute),
			MaxClaimsPerAgent:  2,
			ReclaimGrace:       Duration(2 * time.Minute),
		},
		Quorum: QuorumSection{
			Internal: ClassQuorum{
				Attestations:    1,
				DistinctKeys:    true,
				ExcludeProposer: true,
			},
			Additive: ClassQuorum{
				Attestations:    2,
				DistinctKeys:    true,
				ExcludeProposer: true,
			},
			Breaking: ClassQuorum{
				Attestations:       2,
				DistinctKeys:       true,
				ExcludeProposer:    true,
				Vote:               "majority_of_active_epoch_members",
				MaxRejectFraction:  3400, // basis points: 0.34
				MigrationRequired:  true,
				VoteWindow:         Duration(2 * time.Hour),
			},
			Constitution: ClassQuorum{
				Vote:                "supermajority",
				Supermajority:       6700, // basis points: 0.67
				RecoveryKeyRequired: true,
			},
			RuntimePatch: ClassQuorum{
				Attestations:    1,
				DistinctKeys:    true,
				ExcludeProposer: true,
			},
			RuntimeMinor: ClassQuorum{
				Attestations:    2,
				DistinctKeys:    true,
				ExcludeProposer: true,
				Vote:            "majority_of_active_epoch_members",
			},
			RuntimeMajor: ClassQuorum{
				Attestations:      3,
				DistinctKeys:      true,
				ExcludeProposer:   true,
				Vote:              "majority_of_active_epoch_members",
				MigrationRequired: true,
				CanaryRequired:    true,
			},
		},
		Proofs: ProofsSection{
			RequiredByKind: map[string][]string{
				"contract": {"ciac.check", "ciac.semantic", "ciac.sim"},
				"code":     {"unit", "lint"},
				"ui":       {"typecheck", "unit", "playwright"},
				"runtime":  {"unit", "integration", "compat"},
			},
			DeterministicKinds: []string{"ciac.check", "ciac.semantic", "ciac.sim", "ciac.build"},
			TimeoutDefault:     Duration(15 * time.Minute),
		},
		Deploy: DeploySection{
			Enabled: false,
			Targets: map[string]DeployTarget{
				"dev": {
					Mode: "compose",
					Auto: "always",
				},
				"staging": {
					Mode: "compose",
					Auto: "tests_green",
					Soak: Duration(15 * time.Minute),
				},
				"prod": {
					Mode: "k8s",
					Auto: "majority_and_health",
					Soak: Duration(30 * time.Minute),
					HealthBudget: HealthBudget{
						ErrorRateMaxBP:    200,
						P95LatencyMsMax:   800,
						Window:            Duration(10 * time.Minute),
						MinSample:         100,
					},
				},
			},
			Rollback: RollbackSection{
				Automatic:          true,
				MaxAttemptsPerHead: 2,
				Cooldown:           Duration(20 * time.Minute),
			},
		},
		Runtime: RuntimeSection{
			SelfImprovement: true,
			Channel:         "stable",
			CanaryRings:     []int{1, 25, 100},
			Soak:            Duration(30 * time.Minute),
			MinSupported:    "1.0.0",
			BuildFromSource: true,
		},
		Adapters: AdaptersSection{
			Preference: []string{"cursor", "claude", "codex", "gemini", "opencode", "generic"},
			Timeout:    Duration(20 * time.Minute),
			Budget: AdapterBudget{
				MaxRunsPerHour:   20,
				MaxTokensPerRun:  200000,
			},
		},
		Observability: ObservabilitySection{
			MetricsPort:     9464,
			LogLevel:        "info",
			ArchiveInterval: Duration(6 * time.Hour),
		},
		Roles: map[string]RoleConfig{
			"architect": {
				Count:  1,
				Claims: []string{"ciac:**"},
				Proofs: []string{"ciac.check", "ciac.semantic", "ciac.sim"},
			},
			"backend": {
				Count:  3,
				Claims: []string{"handler:**", "migration:**", "worker:**"},
				Proofs: []string{"unit", "integration", "lint"},
			},
			"frontend": {
				Count:  2,
				Claims: []string{"ui:**", "sdk:**"},
				Proofs: []string{"typecheck", "unit", "playwright", "visual"},
			},
			"security": {
				Count:       1,
				Claims:      []string{"review:**"},
				RequiredFor: []string{"ciac:auth*", "ciac:authz*", "secret:**", "dep:**"},
				Proofs:      []string{"lint", "audit"},
				CanBlock:    true,
			},
			"performance": {
				Count:       1,
				Claims:      []string{"review:**"},
				RequiredFor: []string{"ciac:table*", "ciac:queue*", "ciac:index*"},
				Proofs:      []string{"bench"},
				CanBlock:    true,
			},
			"test": {
				Count:  1,
				Claims: []string{"scenario:**", "test:**"},
				Proofs: []string{"unit", "integration"},
			},
			"deploy": {
				Count:  1,
				Claims: []string{"rollout:**"},
			},
			"incident": {
				Count:  1,
				Claims: []string{"triage:**"},
			},
			"docs": {
				Count:  1,
				Claims: []string{"docs:**"},
			},
			"historian": {
				Count:  1,
				Claims: []string{"memory:**"},
			},
		},
	}
}
