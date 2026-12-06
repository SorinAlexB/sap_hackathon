package twin

import "math"

// Contract statuses.
const (
	Queued = iota
	Active
	Expired
	Cancelled
)

// Contract is a supplier contract. Start is -1 until activation.
type Contract struct {
	ID, Team, Supplier, Store, Qty int
	Offer                          int64
	Dur, Submitted, End, Start     int
	Status                         int
}

// Refund is the cancellation value of a QUEUED/ACTIVE contract at currentTick.
// It is also the contract's contribution to the score.
func Refund(c Contract, currentTick, penaltyPct int) int64 {
	if c.Start < 0 && currentTick >= c.End {
		return 0
	}
	perTick := c.Offer * int64(c.Qty)
	original := perTick * int64(c.Dur)
	remaining := int64(c.Dur)
	if c.Start >= 0 {
		remaining = int64(c.Dur) - int64(currentTick-c.Start)
		if remaining < 0 {
			remaining = 0
		}
	}
	cost := perTick * remaining
	penalty := cost/100*int64(penaltyPct) + (cost%100)*int64(penaltyPct)/100
	r := cost - penalty
	if r > original {
		r = original
	}
	if r < 0 {
		r = 0
	}
	return r
}

// CostPerDelivered is the multiple of the offered price paid per delivered unit for a
// d-tick contract that activates on the first opportunity. With cancelEarly the contract
// is cancelled right after its second-to-last delivery (20% penalty assumed).
func CostPerDelivered(d int, cancelEarly bool) float64 {
	if cancelEarly && d >= 3 {
		return 0.8 + 0.2*float64(d)/float64(d-2)
	}
	if d < 2 {
		return math.Inf(1)
	}
	return float64(d) / float64(d-1)
}

// MaxDuration is the longest contract the server accepts.
func MaxDuration(p Params) int {
	cap := int(math.Floor(float64(p.PlayingTicks) * p.MaxContractFrac))
	if cap > p.PlayingTicks {
		cap = p.PlayingTicks
	}
	if cap < 1 {
		cap = 1
	}
	return cap
}
