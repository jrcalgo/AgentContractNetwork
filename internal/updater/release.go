package updater

import (
	"encoding/json"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

// ParseRelease extracts a RuntimeRelease from an envelope body.
func ParseRelease(env *wire.Envelope) (*wire.RuntimeRelease, error) {
	var rel wire.RuntimeRelease
	if err := json.Unmarshal(env.Body, &rel); err != nil {
		return nil, err
	}
	return &rel, nil
}
