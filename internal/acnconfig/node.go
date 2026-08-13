package acnconfig

// NodeConfig is the per-machine ~/.acn/node.yaml schema (not governed).
type NodeConfig struct {
	Node     NodeSection              `yaml:"node" json:"node"`
	Adapters map[string]AdapterBinCfg `yaml:"adapters" json:"adapters"`
	Paths    PathsSection             `yaml:"paths" json:"paths"`
}

type NodeSection struct {
	Name           string   `yaml:"name" json:"name"`
	Roles          []string `yaml:"roles" json:"roles"`
	PolicySigner   bool     `yaml:"policy_signer" json:"policy_signer"`
	DeployExecutor bool     `yaml:"deploy_executor" json:"deploy_executor"`
	MeshMode       string   `yaml:"mesh_mode" json:"mesh_mode"` // client | daemon
	Peers          []string `yaml:"peers" json:"peers"`
}

type AdapterBinCfg struct {
	Bin  string   `yaml:"bin" json:"bin"`
	Args []string `yaml:"args" json:"args"`
}

type PathsSection struct {
	Worktrees string `yaml:"worktrees" json:"worktrees"`
	Cache     string `yaml:"cache" json:"cache"`
	Keys      string `yaml:"keys" json:"keys"`
}

// DefaultNode returns a NodeConfig with sensible local defaults.
func DefaultNode(hostname string) NodeConfig {
	return NodeConfig{
		Node: NodeSection{
			Name:     hostname,
			Roles:    []string{},
			MeshMode: "client",
			Peers:    []string{},
		},
		Adapters: map[string]AdapterBinCfg{
			"cursor": {Bin: "cursor-agent", Args: []string{"--print"}},
		},
		Paths: PathsSection{
			Worktrees: "~/.acn/worktrees",
			Cache:     "~/.acn/cache",
			Keys:      "~/.acn/keys",
		},
	}
}
