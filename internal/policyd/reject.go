package policyd

import (
	"github.com/jrcalgo/AgentContract/internal/policy"
)

func rejectDec(code, explain, remedy string) policy.Decision {
	return policy.Decision{Code: code, Explain: explain, Remedy: remedy}
}
