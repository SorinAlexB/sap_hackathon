// Package eval scores parameter changes the way the competition scores teams, and decides with
// statistics whether a change is real: a competition-shaped loss, paired bootstrap p-values,
// Benjamini-Hochberg false-discovery control, power analysis and an adoption gate.
package eval

import (
	"math"
	"sort"
)

// Game is one paired game: our net worth with the tested parameters (W), with the default
// parameters on the identical game (WDefault), and the best rival's net worth (WBestRival).
type Game struct {
	W, WDefault, WBestRival int64
	DNQ                     bool
}

// LossParams weight the loss components.
type LossParams struct {
	Alpha  float64 // weight of the hinge term (losing to the best rival)
	Beta   float64 // weight of the tail term (CVaR)
	CVaRQ  float64 // share of worst games averaged by CVaR
	ClipLo float64 // clip of W / WBestRival (a crushing loss counts as ClipLo)
	ClipHi float64
}

// DefaultLossParams: alpha 1, beta 0.5, worst 10%, ratio clipped to [0.5, 2].
func DefaultLossParams() LossParams {
	return LossParams{Alpha: 1, Beta: 0.5, CVaRQ: 0.10, ClipLo: 0.5, ClipHi: 2}
}

func pos(x int64) float64 { return math.Max(1, float64(x)) }

// Loss returns total = growth + Alpha*hinge + Beta*cvar (lower is better), its parts, and whether a
// game ended without a store (disqualified).
//
//	growth = -mean(log(W/WDefault))                     Kelly / log-utility growth
//	hinge  = mean(max(0, 1 - clip(W/WBestRival)))       losing to the best rival (rank)
//	cvar   = mean of the worst CVaRQ of -log(W/WDefault) tail risk (expected shortfall)
func Loss(games []Game, p LossParams) (total, growth, hinge, cvar float64, disqualified bool) {
	if len(games) == 0 {
		return 0, 0, 0, 0, false
	}
	neg := make([]float64, len(games))
	for i, g := range games {
		if g.DNQ {
			disqualified = true
		}
		neg[i] = -math.Log(pos(g.W) / pos(g.WDefault))
		growth += neg[i]
		r := math.Min(p.ClipHi, math.Max(p.ClipLo, pos(g.W)/pos(g.WBestRival)))
		hinge += math.Max(0, 1-r)
	}
	growth /= float64(len(games))
	hinge /= float64(len(games))
	sort.Sort(sort.Reverse(sort.Float64Slice(neg)))
	k := int(math.Ceil(p.CVaRQ * float64(len(neg))))
	if k < 1 {
		k = 1
	}
	for _, x := range neg[:k] {
		cvar += x
	}
	cvar /= float64(k)
	total = growth + p.Alpha*hinge + p.Beta*cvar
	return
}
