package testkit

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/adapter"
	"github.com/jrcalgo/AgentContract/internal/agent"
	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/fence"
	"github.com/jrcalgo/AgentContract/internal/gitx"
	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/kvstore"
	"github.com/jrcalgo/AgentContract/internal/policyd"
	"github.com/jrcalgo/AgentContract/internal/roles"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// Network is an in-process multi-agent harness.
type Network struct {
	URL       string
	Dir       string
	Config    *acnconfig.NetworkConfig
	Bus       *bus.Conn
	Store     *kvstore.Store
	Policy    *identity.PolicyKey
	NetworkID string
	Gate      *fence.Gate
	cleanup   func()
}

// Boot creates a temp git repo, embedded NATS, stream/KV, and policy key.
func Boot(t testing.TB) *Network {
	t.Helper()
	url, stop := StartNATS(t)
	n, err := bootAt(url, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	n.cleanup = func() { n.Bus.Close(); stop() }
	t.Cleanup(n.cleanup)
	return n
}

// BootStandalone boots without testing.TB (for CLI sim).
func BootStandalone() (*Network, error) {
	url, stop, err := StartNATSStandalone()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "acn-sim-*")
	if err != nil {
		stop()
		return nil, err
	}
	n, err := bootAt(url, dir)
	if err != nil {
		stop()
		return nil, err
	}
	n.cleanup = func() { n.Bus.Close(); stop(); _ = os.RemoveAll(dir) }
	return n, nil
}

func bootAt(url, dir string) (*Network, error) {
	if err := gitInit(dir); err != nil {
		return nil, err
	}
	id, err := fence.DeriveFromDir(dir, "sim")
	if err != nil {
		return nil, err
	}
	policy, err := identity.GeneratePolicy()
	if err != nil {
		return nil, err
	}
	cfg := acnconfig.Defaults()
	cfg.Network.Name = "sim"
	cfg.Network.ID = id.NetworkID
	cfg.Identity.Repo = id.RepoNormalized
	cfg.Identity.RepoNormalized = id.RepoNormalized
	cfg.Identity.Branch = id.Branch
	cfg.Identity.RootCommit = id.RootCommit
	cfg.Identity.PolicyPubkey = policy.PublicString()
	cfg.Identity.RecoveryPubkey = "Rtest"
	cfg.Mesh.TLS = false
	cfg.Quorum.Additive.Attestations = 1
	cfg.Quorum.Additive.ExcludeProposer = true
	cfg.Quorum.Internal.Attestations = 1

	c, err := bus.Connect(bus.Config{URL: url, Name: "sim", StreamName: "ACN", SubjectPref: "acn"})
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	if err := c.EnsureStream(ctx, time.Hour, 1<<20, 1); err != nil {
		c.Close()
		return nil, err
	}
	store := &kvstore.Store{JS: c.JS}
	if err := store.EnsureAll(ctx, time.Minute, 90*time.Second, time.Minute); err != nil {
		c.Close()
		return nil, err
	}
	gate := fence.NewGate(*id)
	return &Network{
		URL: url, Dir: dir, Config: &cfg, Bus: c, Store: store,
		Policy: policy, NetworkID: id.NetworkID, Gate: gate,
	}, nil
}

func gitInit(dir string) error {
	steps := [][]string{
		{"init"},
		{"config", "user.email", "acn@test"},
		{"config", "user.name", "acn"},
		{"remote", "add", "origin", "https://github.com/example/acn-test.git"},
	}
	for _, args := range steps {
		if err := runGit(dir, args...); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("test\n"), 0o644); err != nil {
		return err
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "init"}, {"branch", "-M", "main"}} {
		if err := runGit(dir, args...); err != nil {
			return err
		}
	}
	return nil
}

func runGit(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=acn", "GIT_AUTHOR_EMAIL=acn@test",
		"GIT_COMMITTER_NAME=acn", "GIT_COMMITTER_EMAIL=acn@test")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %v: %w (%s)", args, err, out)
	}
	return nil
}

// Close releases resources for standalone boots.
func (n *Network) Close() {
	if n.cleanup != nil {
		n.cleanup()
	}
}

// StartPolicyd runs policyd in the background.
func (n *Network) StartPolicyd(ctx context.Context) {
	d := &policyd.Daemon{
		Bus: n.Bus, Store: n.Store, Gate: n.Gate, Policy: n.Policy,
		Config: n.Config, NetworkID: n.NetworkID, Repo: gitx.Repo{Dir: n.Dir},
	}
	go func() { _ = d.Run(ctx) }()
	time.Sleep(200 * time.Millisecond)
}

// NewMember creates a member key.
func (n *Network) NewMember() (*identity.MemberKey, error) {
	return identity.GenerateMember()
}

// ProposeOnce runs a scripted agent cycle.
func (n *Network) ProposeOnce(ctx context.Context, member *identity.MemberKey, edits map[string]string, goal wire.IntentGoal, scope string) (*wire.Proposal, error) {
	ad := &adapter.FakeAdapter{Edits: edits}
	bundle := &roles.Bundle{Role: "backend", Claims: []string{scope}, Proofs: []string{"unit"}}
	loop := &agent.Loop{Cfg: agent.Config{
		Bus: n.Bus, Store: n.Store, Gate: n.Gate, Member: member, Adapter: ad, Bundle: bundle,
		Repo: gitx.Repo{Dir: n.Dir}, NetworkID: n.NetworkID, Name: "agent", Runtime: "1.0.0",
		Worktrees: filepath.Join(n.Dir, ".worktrees"),
	}}
	return loop.RunOnce(ctx, goal, scope)
}

// PublishAttest publishes a pass attestation for a proposal.
func (n *Network) PublishAttest(ctx context.Context, attestor *identity.MemberKey, prop *wire.Proposal) error {
	pub, _ := attestor.PublicKey()
	att := wire.Attestation{
		ProposalID: prop.ProposalID, Revision: prop.Revision, Attestor: pub,
		Runtime: "1.0.0", BaseHead: prop.BaseHead, Verdict: "pass",
		Proofs: []wire.ProofResult{{Kind: "unit", Tool: "noop", Status: "pass", DurationMs: 1}},
	}
	env, err := wire.NewEnvelope(n.NetworkID, 0, wire.KindAttestResult, wire.Actor{Name: "attestor"}, att)
	if err != nil {
		return err
	}
	if err := wire.SignEnvelope(env, wire.MemberSigner{Key: attestor}); err != nil {
		return err
	}
	return n.Bus.Publish(ctx, env)
}
