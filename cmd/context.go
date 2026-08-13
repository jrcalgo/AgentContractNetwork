package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/fence"
	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/kvstore"
)

type runtimeCtx struct {
	Network *acnconfig.NetworkConfig
	Node    *acnconfig.NodeConfig
	Gate    *fence.Gate
	Member  *identity.MemberKey
	Policy  *identity.PolicyKey
	Bus     *bus.Conn
	Store   *kvstore.Store
	RepoDir string
}

func loadRuntime(requireMesh bool) (*runtimeCtx, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	netPath := flagNetwork
	if netPath == "" {
		netPath = filepath.Join(cwd, "network.yaml")
	}
	net, err := acnconfig.LoadNetwork(netPath)
	if err != nil {
		return nil, fmt.Errorf("load network.yaml: %w", err)
	}
	nodePath := flagConfig
	if nodePath == "" {
		nodePath = filepath.Join(homeACN(), "node.yaml")
	}
	node, err := acnconfig.LoadNode(nodePath)
	if err != nil {
		return nil, fmt.Errorf("load node.yaml: %w", err)
	}

	expected := fence.Identity{
		RepoNormalized: net.Identity.RepoNormalized,
		Branch:         net.Identity.Branch,
		RootCommit:     net.Identity.RootCommit,
		NetworkName:    net.Network.Name,
		NetworkID:      net.Network.ID,
	}
	gate := fence.NewGate(expected)
	if !flagNoFence {
		obs, err := fence.DeriveFromDir(cwd, net.Network.Name)
		if err != nil {
			return nil, fmt.Errorf("fence derive: %w", err)
		}
		if reason := fence.Compare(expected, *obs); reason != "" {
			gate.MarkDiverged(reason, obs)
			return nil, fmt.Errorf("fence diverged: %s", reason)
		}
		if err := gate.Check(); err != nil {
			return nil, err
		}
	}

	keysDir := filepath.Join(homeACN(), "keys", net.Network.Name)
	member, err := identity.LoadMemberSeed(filepath.Join(keysDir, "member.nk"))
	if err != nil {
		return nil, fmt.Errorf("load member key: %w", err)
	}

	rc := &runtimeCtx{Network: net, Node: node, Gate: gate, Member: member, RepoDir: cwd}

	polPath := filepath.Join(keysDir, "policy.pem")
	if _, err := os.Stat(polPath); err == nil {
		pk, err := identity.LoadPolicyPrivate(polPath)
		if err == nil {
			rc.Policy = pk
		}
	}

	if !requireMesh {
		return rc, nil
	}

	url := fmt.Sprintf("nats://%s:%d", net.Mesh.Host, net.Mesh.ClientPort)
	c, err := bus.Connect(bus.Config{
		URL: url, Name: node.Node.Name, StreamName: net.Mesh.Stream, SubjectPref: net.Mesh.SubjectPrefix,
		Timeout: 5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("mesh connect: %w", err)
	}
	rc.Bus = c
	rc.Store = &kvstore.Store{JS: c.JS}
	return rc, nil
}

func (r *runtimeCtx) Close() {
	if r.Bus != nil {
		r.Bus.Close()
	}
}
