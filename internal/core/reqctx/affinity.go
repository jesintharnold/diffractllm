package reqctx

type AffinityOutcome string

const (
	AffinityNone    AffinityOutcome = "none"
	AffinityNew     AffinityOutcome = "new"
	AffinityHit     AffinityOutcome = "hit"
	AffinityRebound AffinityOutcome = "rebound"
	AffinityPinned  AffinityOutcome = "pinned"
	AffinitySkipped AffinityOutcome = "skipped"
)

type AffinityReason string

const (
	ReasonIneligible      AffinityReason = "ineligible"
	ReasonUpstreamFailure AffinityReason = "upstream_failure"
	ReasonStoreFull       AffinityReason = "store_full"
	ReasonOptOut          AffinityReason = "opt_out"
)

// Affinity is what session affinity did for one request; an empty Outcome means it is off.
type Affinity struct {
	Session string
	Source  string
	Key     [16]byte
	Outcome AffinityOutcome
	Reason  AffinityReason
}
