package auction

import "spicerush/agent"

// PlanForTest exposes the current round plan (amount upper bound and ceiling) to other packages' tests.
func (d *Decider) PlanForTest() (amount, ceiling int64) { return d.plan.amount, d.plan.ceiling }

// LaterSurplusForTest exposes the opportunity-cost sampler to other packages' tests.
func (d *Decider) LaterSurplusForTest(v agent.AuctionView, profit, ref map[int]float64, k int, budget float64) float64 {
	return d.laterSurplus(v, profit, ref, k, budget)
}
