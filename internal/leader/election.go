package leader

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// LeaderCount derives the number of leaders for an epoch.
func LeaderCount(cfg acnconfig.LeadershipSection, active int) int {
	var n int
	switch cfg.Mode {
	case "fixed":
		n = cfg.FixedCount
	default:
		if cfg.Ratio < 1 {
			cfg.Ratio = 5
		}
		n = int(math.Ceil(float64(active) / float64(cfg.Ratio)))
	}
	if n < cfg.MinLeaders {
		n = cfg.MinLeaders
	}
	if cfg.MaxLeaders > 0 && n > cfg.MaxLeaders {
		n = cfg.MaxLeaders
	}
	if n < 1 {
		n = 1
	}
	return n
}

// Elect runs the deterministic election algorithm.
func Elect(networkID string, epoch int64, parentHead string, members []wire.EpochMember, cfg acnconfig.LeadershipSection) []wire.EpochLeader {
	seed := sha256.Sum256([]byte(fmt.Sprintf("acn.elect.v1%s%d%s", networkID, epoch, parentHead)))
	excluded := map[string]bool{}
	for _, r := range cfg.ExcludedRoles {
		excluded[r] = true
	}
	type cand struct {
		m    wire.EpochMember
		rank string
	}
	var cs []cand
	for _, m := range members {
		if excluded[m.Role] {
			continue
		}
		h := sha256.Sum256(append(seed[:], []byte(m.Pub)...))
		cs = append(cs, cand{m: m, rank: hex.EncodeToString(h[:])})
	}
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].rank == cs[j].rank {
			return cs[i].m.Pub < cs[j].m.Pub
		}
		return cs[i].rank < cs[j].rank
	})
	n := LeaderCount(cfg, len(members))
	if len(cfg.Domains) == 0 {
		cfg.Domains = []string{"product"}
	}
	var leaders []wire.EpochLeader
	for i := 0; i < len(cs) && len(leaders) < n; i++ {
		leaders = append(leaders, wire.EpochLeader{
			Pub:    cs[i].m.Pub,
			Domain: cfg.Domains[len(leaders)%len(cfg.Domains)],
		})
	}
	return leaders
}
