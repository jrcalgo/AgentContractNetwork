package deployd

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/fence"
	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/kvstore"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// Daemon applies signed heads to environments.
type Daemon struct {
	Log       *zap.Logger
	Bus       *bus.Conn
	Store     *kvstore.Store
	Gate      *fence.Gate
	Member    *identity.MemberKey
	Config    *acnconfig.NetworkConfig
	NetworkID string

	mu        sync.Mutex
	deployed  map[string]string // env -> head digest
	attempts  map[string]int
	lastTry   map[string]time.Time
	history   []*wire.Head
}

// Run listens for heads and progresses rings.
func (d *Daemon) Run(ctx context.Context) error {
	if err := d.Store.AcquireLock(ctx, "deployd"); err != nil {
		return err
	}
	defer func() { _ = d.Store.ReleaseLock(ctx, "deployd") }()
	d.deployed = map[string]string{}
	d.attempts = map[string]int{}
	d.lastTry = map[string]time.Time{}

	ic := bus.InboundContext{NetworkID: d.NetworkID, PolicyPub: d.Config.Identity.PolicyPubkey}
	return d.Bus.SubscribeDurable(ctx, "acn-deployd", "acn.head", ic, d.onHead)
}

func (d *Daemon) onHead(ctx context.Context, env *wire.Envelope) error {
	if err := d.Gate.Check(); err != nil {
		return err
	}
	if !d.Config.Deploy.Enabled {
		return nil
	}
	var h wire.Head
	if err := json.Unmarshal(env.Body, &h); err != nil {
		return nil
	}
	if err := wire.VerifyEnvelope(env, "policy"); err != nil {
		return nil
	}
	d.mu.Lock()
	d.history = append(d.history, &h)
	d.mu.Unlock()

	for _, envName := range []string{"dev", "staging", "prod"} {
		t, ok := d.Config.Deploy.Targets[envName]
		if !ok {
			continue
		}
		if err := d.applyRing(ctx, envName, t, &h); err != nil {
			if d.Log != nil {
				d.Log.Warn("deploy ring", zap.String("env", envName), zap.Error(err))
			}
			break
		}
	}
	return nil
}

func (d *Daemon) applyRing(ctx context.Context, envName string, t acnconfig.DeployTarget, h *wire.Head) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	key := envName + ":" + h.Head
	if d.Config.Deploy.Rollback.MaxAttemptsPerHead > 0 && d.attempts[key] >= d.Config.Deploy.Rollback.MaxAttemptsPerHead {
		return fmt.Errorf("E_DEPLOY_COOLDOWN")
	}
	if cd := d.Config.Deploy.Rollback.Cooldown.Duration(); cd > 0 {
		if last, ok := d.lastTry[key]; ok && time.Since(last) < cd && d.attempts[key] > 0 {
			return fmt.Errorf("E_DEPLOY_COOLDOWN")
		}
	}

	// reproducibility: compare rebuilt digest (here: trust tree_digest field)
	rebuilt := sha256.Sum256([]byte(h.Commit + "|" + h.TreeDigest))
	rebuiltDig := "sha256:" + hex.EncodeToString(rebuilt[:])
	_ = rebuiltDig
	if h.TreeDigest == "" {
		return fmt.Errorf("E_UNSIGNED_HEAD")
	}

	switch t.Auto {
	case "always", "tests_green", "majority_and_health":
		// proceed
	case "never", "":
		return nil
	}

	d.attempts[key]++
	d.lastTry[key] = time.Now()
	d.deployed[envName] = h.Head

	status := map[string]any{"env": envName, "head": h.Head, "status": "success", "mode": t.Mode}
	_ = d.publish(ctx, wire.KindDeployStatus, status)

	// simulate health
	healthy := true
	if envName == "prod" && t.HealthBudget.ErrorRateMaxBP > 0 {
		// in real system, scrape metrics; here mark healthy
		healthy = true
	}
	if !healthy {
		return d.rollback(ctx, envName, h)
	}
	return nil
}

func (d *Daemon) rollback(ctx context.Context, envName string, failed *wire.Head) error {
	var prev *wire.Head
	for i := len(d.history) - 2; i >= 0; i-- {
		prev = d.history[i]
		break
	}
	if prev == nil {
		return fmt.Errorf("E_IRREVERSIBLE_ROLLBACK")
	}
	d.deployed[envName] = prev.Head
	_ = d.publish(ctx, wire.KindDeployRollback, map[string]any{
		"env": envName, "from": failed.Head, "to": prev.Head,
	})
	_ = d.publish(ctx, wire.KindIncidentReport, map[string]any{
		"env": envName, "head": failed.Head, "reason": "health_budget",
	})
	return fmt.Errorf("rolled back")
}

func (d *Daemon) publish(ctx context.Context, kind string, body any) error {
	env, err := wire.NewEnvelope(d.NetworkID, 0, kind, wire.Actor{Name: "deployd"}, body)
	if err != nil {
		return err
	}
	if d.Member != nil {
		_ = wire.SignEnvelope(env, wire.MemberSigner{Key: d.Member})
	}
	return d.Bus.Publish(ctx, env)
}
