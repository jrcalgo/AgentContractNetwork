package acnconfig

import (
	"fmt"
	"strings"
)

// ValidationError collects field-path errors.
type ValidationError struct {
	Errors []FieldError
}

type FieldError struct {
	Path    string
	Value   any
	Message string
}

func (e *ValidationError) Error() string {
	if len(e.Errors) == 0 {
		return "validation failed"
	}
	parts := make([]string, 0, len(e.Errors))
	for _, fe := range e.Errors {
		parts = append(parts, fmt.Sprintf("%s: %s (got %v)", fe.Path, fe.Message, fe.Value))
	}
	return strings.Join(parts, "; ")
}

func (e *ValidationError) add(path string, value any, msg string) {
	e.Errors = append(e.Errors, FieldError{Path: path, Value: value, Message: msg})
}

func (e *ValidationError) ok() error {
	if len(e.Errors) == 0 {
		return nil
	}
	return e
}

// ValidateNetwork validates a NetworkConfig with cross-field constraints.
func ValidateNetwork(c *NetworkConfig) error {
	ve := &ValidationError{}

	if c.Version != 1 {
		ve.add("version", c.Version, "must be 1")
	}
	if strings.TrimSpace(c.Network.Name) == "" {
		ve.add("network.name", c.Network.Name, "required")
	}
	if c.Network.EpochLength.Duration() <= 0 {
		ve.add("network.epoch_length", c.Network.EpochLength, "must be positive")
	}

	switch c.Leadership.Mode {
	case "ratio", "fixed":
	default:
		ve.add("leadership.mode", c.Leadership.Mode, "must be 'ratio' or 'fixed'")
	}
	if c.Leadership.Mode == "ratio" && c.Leadership.Ratio < 1 {
		ve.add("leadership.ratio", c.Leadership.Ratio, "required and >= 1 when mode is ratio")
	}
	if c.Leadership.Mode == "fixed" && c.Leadership.FixedCount < 1 {
		ve.add("leadership.fixed_count", c.Leadership.FixedCount, "required and >= 1 when mode is fixed")
	}
	if c.Leadership.MinLeaders < 1 {
		ve.add("leadership.min_leaders", c.Leadership.MinLeaders, "must be >= 1")
	}
	if c.Leadership.MaxLeaders < c.Leadership.MinLeaders {
		ve.add("leadership.max_leaders", c.Leadership.MaxLeaders, "must be >= min_leaders")
	}
	switch c.Leadership.Collision {
	case "priority", "domain_partition", "council_majority":
	default:
		ve.add("leadership.collision", c.Leadership.Collision, "must be priority|domain_partition|council_majority")
	}
	if len(c.Leadership.Domains) == 0 {
		ve.add("leadership.domains", c.Leadership.Domains, "must have at least one domain")
	}

	if c.Work.LeaseTTL.Duration() <= 0 {
		ve.add("work.lease_ttl", c.Work.LeaseTTL, "must be positive")
	}
	if c.Work.LeaseRenewInterval.Duration() <= 0 {
		ve.add("work.lease_renew_interval", c.Work.LeaseRenewInterval, "must be positive")
	}
	if c.Work.LeaseRenewInterval.Duration()*3 > c.Work.LeaseTTL.Duration() {
		ve.add("work.lease_renew_interval", c.Work.LeaseRenewInterval,
			"must be at least 3x smaller than lease_ttl")
	}
	if c.Work.MaxClaimsPerAgent < 1 {
		ve.add("work.max_claims_per_agent", c.Work.MaxClaimsPerAgent, "must be >= 1")
	}

	if c.Quorum.Additive.Attestations < 1 {
		ve.add("quorum.additive.attestations", c.Quorum.Additive.Attestations, "must be >= 1")
	}
	if c.Quorum.Breaking.MaxRejectFraction < 0 || c.Quorum.Breaking.MaxRejectFraction > 10000 {
		ve.add("quorum.breaking.max_reject_fraction", c.Quorum.Breaking.MaxRejectFraction,
			"must be 0..10000 basis points")
	}
	if c.Quorum.Constitution.Supermajority < 5000 || c.Quorum.Constitution.Supermajority > 10000 {
		ve.add("quorum.constitution.supermajority", c.Quorum.Constitution.Supermajority,
			"must be 5000..10000 basis points")
	}

	totalRoles := 0
	for name, r := range c.Roles {
		if r.Count < 0 {
			ve.add("roles."+name+".count", r.Count, "must be >= 0")
		}
		totalRoles += r.Count
	}
	minAttest := c.Quorum.Additive.Attestations
	if c.Quorum.Additive.ExcludeProposer {
		minAttest++
	}
	if totalRoles > 0 && totalRoles < minAttest {
		ve.add("roles", totalRoles,
			fmt.Sprintf("total role count %d is less than additive quorum needs (%d)", totalRoles, minAttest))
	}

	if c.Mesh.ClientPort < 1 || c.Mesh.ClientPort > 65535 {
		ve.add("mesh.client_port", c.Mesh.ClientPort, "must be 1..65535")
	}
	if c.Mesh.ClusterPort < 1 || c.Mesh.ClusterPort > 65535 {
		ve.add("mesh.cluster_port", c.Mesh.ClusterPort, "must be 1..65535")
	}
	if c.Mesh.ClientPort == c.Mesh.ClusterPort {
		ve.add("mesh.cluster_port", c.Mesh.ClusterPort, "must differ from client_port")
	}
	if c.Mesh.Replicas < 1 || c.Mesh.Replicas > 5 {
		ve.add("mesh.replicas", c.Mesh.Replicas, "must be 1..5")
	}

	if c.Deploy.Enabled {
		if prod, ok := c.Deploy.Targets["prod"]; ok {
			if prod.Auto != "" && prod.Auto != "never" && !c.Deploy.Rollback.Automatic {
				ve.add("deploy.rollback.automatic", false,
					"required when deploy.targets.prod.auto is enabled")
			}
		}
	}

	switch c.Observability.LogLevel {
	case "debug", "info", "warn", "error":
	case "":
		ve.add("observability.log_level", c.Observability.LogLevel, "required")
	default:
		ve.add("observability.log_level", c.Observability.LogLevel, "must be debug|info|warn|error")
	}

	for i, name := range c.Adapters.Preference {
		if !KnownAdapters[name] {
			ve.add(fmt.Sprintf("adapters.preference[%d]", i), name, "must be a known adapter")
		}
	}
	for name, model := range c.Adapters.Models {
		if !KnownAdapters[name] {
			ve.add("adapters.models."+name, name, "must be a known adapter")
			continue
		}
		if strings.TrimSpace(model) == "" {
			ve.add("adapters.models."+name, model, "must be non-empty")
		}
	}

	return ve.ok()
}

// ValidateNode validates a NodeConfig.
func ValidateNode(c *NodeConfig) error {
	ve := &ValidationError{}
	if strings.TrimSpace(c.Node.Name) == "" {
		ve.add("node.name", c.Node.Name, "required")
	}
	switch c.Node.MeshMode {
	case "client", "daemon":
	default:
		ve.add("node.mesh_mode", c.Node.MeshMode, "must be client|daemon")
	}
	switch c.Node.AgentOutput {
	case "", "quiet", "attached":
	default:
		ve.add("node.agent_output", c.Node.AgentOutput, "must be quiet|attached")
	}
	for name, a := range c.Adapters {
		if !KnownAdapters[name] {
			ve.add("adapters."+name, name, "must be a known adapter")
			continue
		}
		if strings.TrimSpace(a.Model) != "" {
			flag := a.ModelFlag
			if flag == "" {
				flag = DefaultModelFlags[name]
			}
			if flag == "" {
				ve.add("adapters."+name+".model_flag", a.ModelFlag,
					"required when model is set and adapter has no default model flag")
			}
		}
	}
	return ve.ok()
}
