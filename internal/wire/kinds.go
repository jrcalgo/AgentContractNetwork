package wire

// Message kinds (envelope.kind values).
const (
	KindEpoch           = "gov.epoch"
	KindLeaderElect     = "gov.leader.elect"
	KindLeaderChallenge = "gov.leader.challenge"
	KindLeaderRevoke    = "gov.leader.revoke"
	KindConstitution    = "gov.constitution"

	KindIntentGoal      = "intent.goal"
	KindIntentCancel    = "intent.cancel"
	KindIntentSupersede = "intent.supersede"

	KindWorkClaim   = "work.claim"
	KindWorkRenew   = "work.renew"
	KindWorkRelease = "work.release"
	KindWorkExpire  = "work.expire"

	KindPropContract = "prop.contract"
	KindPropCode     = "prop.code"
	KindPropUI       = "prop.ui"
	KindPropRuntime  = "prop.runtime"

	KindAttestResult  = "attest.result"
	KindReviewVerdict = "review.verdict"
	KindVoteCast      = "vote.cast"

	KindHead   = "head"
	KindReject = "reject"

	KindDeployPropose  = "deploy.propose"
	KindDeployApply    = "deploy.apply"
	KindDeployStatus   = "deploy.status"
	KindDeployHealth   = "deploy.health"
	KindDeployRollback = "deploy.rollback"

	KindRuntimeRelease  = "runtime.release"
	KindRuntimeRollout  = "runtime.rollout"
	KindRuntimeRollback = "runtime.rollback"

	KindNodeHello     = "node.hello"
	KindNodeHeartbeat = "node.heartbeat"
	KindNodeHalted    = "node.halted"

	KindIncidentReport  = "incident.report"
	KindIncidentResolve = "incident.resolve"

	KindMemorySummary  = "memory.summary"
	KindMemoryDecision = "memory.decision"
)

// KindToSubject maps kind to NATS subject under acn.
func KindToSubject(kind string) string {
	return "acn." + kind
}

// RegisteredKinds is the set of known kinds.
var RegisteredKinds = map[string]bool{
	KindEpoch: true, KindLeaderElect: true, KindLeaderChallenge: true, KindLeaderRevoke: true, KindConstitution: true,
	KindIntentGoal: true, KindIntentCancel: true, KindIntentSupersede: true,
	KindWorkClaim: true, KindWorkRenew: true, KindWorkRelease: true, KindWorkExpire: true,
	KindPropContract: true, KindPropCode: true, KindPropUI: true, KindPropRuntime: true,
	KindAttestResult: true, KindReviewVerdict: true, KindVoteCast: true,
	KindHead: true, KindReject: true,
	KindDeployPropose: true, KindDeployApply: true, KindDeployStatus: true, KindDeployHealth: true, KindDeployRollback: true,
	KindRuntimeRelease: true, KindRuntimeRollout: true, KindRuntimeRollback: true,
	KindNodeHello: true, KindNodeHeartbeat: true, KindNodeHalted: true,
	KindIncidentReport: true, KindIncidentResolve: true,
	KindMemorySummary: true, KindMemoryDecision: true,
}

// PolicyOnlyKinds may only be signed/published by the policy key.
var PolicyOnlyKinds = map[string]bool{
	KindEpoch: true, KindLeaderElect: true, KindLeaderRevoke: true,
	KindHead: true, KindReject: true, KindRuntimeRelease: true,
}
