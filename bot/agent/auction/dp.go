package auction

import (
	"math"
	"sort"

	"spicerush/agent"
)

// Clearing prices of every auction round in four live games (game 15, the durlea game, practice
// games 20 and 67), as a share of the starting cash, by store tier. Rivals bid most of their cash
// for two-zone stores and next to nothing for one-zone stores; a third of those go for 0-1 coins.
var (
	priorTwoZone = []float64{0.062, 0.111, 0.154, 0.211, 0.239, 0.263, 0.316, 0.346, 0.365, 0.436, 0.452, 0.485,
		0.517, 0.518, 0.524, 0.53, 0.586, 0.622, 0.631, 0.633, 0.662, 0.676, 0.685, 0.7, 0.7, 0.7, 0.706, 0.713, 0.72,
		0.737, 0.755, 0.76, 0.762, 0.783, 0.787, 0.792, 0.795, 0.804, 0.836, 0.836, 0.849, 0.852, 0.863, 0.902,
		0.911, 0.92, 0.925, 0.934, 0.95}
	priorOneZone = []float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0.001, 0.001, 0.001, 0.001, 0.001, 0.005, 0.006, 0.006, 0.006, 0.007, 0.007, 0.008,
		0.008, 0.008, 0.011, 0.011, 0.024, 0.025, 0.029, 0.03, 0.032, 0.032, 0.036, 0.039, 0.041, 0.043, 0.043,
		0.047, 0.055, 0.055, 0.056, 0.058, 0.059, 0.064, 0.066, 0.074, 0.079, 0.088, 0.093, 0.096, 0.119, 0.14,
		0.14, 0.143, 0.158, 0.167, 0.186, 0.186, 0.21, 0.21, 0.21, 0.241, 0.257, 0.257, 0.257, 0.26, 0.264, 0.277,
		0.278, 0.294, 0.3, 0.347, 0.357, 0.357, 0.357, 0.358, 0.434, 0.548, 0.577, 0.72, 0.744, 0.782, 0.89, 0.927}
)

func tierOf(v agent.AuctionView, s int) int {
	if len(v.Stores[s].Zones) >= 2 {
		return 1
	}
	return 0
}

// priceModel is the distribution of the best rival bid per tier, in coins, sorted, with weights.
type priceModel struct {
	x [2][]float64
	w [2][]float64
}

// clearing builds the model: the live-game prior plus this game's closed rounds (weight ObsW each),
// capped by the cash of the richest rival that can still buy.
func (d *Decider) clearing(v agent.AuctionView) priceModel {
	start := float64(v.P.StartingBalance)
	if start <= 0 {
		start = 100000
	}
	rich := -1.0
	for i, t := range v.Teams {
		if i != v.Me && t.Stores < v.P.MaxStoresPerTeam && t.Cash >= v.P.MinBid {
			rich = math.Max(rich, float64(t.Cash))
		}
	}
	type pw struct{ x, w float64 }
	var pts [2][]pw
	for t, pr := range [2][]float64{priorOneZone, priorTwoZone} {
		for _, f := range pr {
			pts[t] = append(pts[t], pw{f * start, 1})
		}
	}
	obsW := d.P.DPObsW
	if obsW <= 0 {
		obsW = 2
	}
	for _, c := range v.Closed {
		if c.Winner == v.Me || c.Store < 0 || c.Store >= len(v.Stores) {
			continue
		}
		p := 0.0
		if c.Winner >= 0 {
			p = float64(c.Price)
		}
		pts[tierOf(v, c.Store)] = append(pts[tierOf(v, c.Store)], pw{p, obsW})
	}
	var m priceModel
	for t := range pts {
		sort.Slice(pts[t], func(a, b int) bool { return pts[t][a].x < pts[t][b].x })
		for _, p := range pts[t] {
			x := p.x
			if rich < 0 {
				x = 0 // nobody else can buy: any bid wins
			} else if x > rich {
				x = rich
			}
			m.x[t] = append(m.x[t], x)
			m.w[t] = append(m.w[t], p.w)
		}
	}
	return m
}

// win is the probability that a bid of b beats the best rival bid of tier t.
func (m priceModel) win(t int, b float64) float64 {
	tot, below := 0.0, 0.0
	for i, x := range m.x[t] {
		tot += m.w[t][i]
		if x < b {
			below += m.w[t][i]
		}
	}
	if tot == 0 {
		return 1
	}
	return below / tot
}

// planDP chooses the bid for the open round by dynamic programming over the rounds still to come:
// each later round offers a store drawn from the remaining ones, a bid b wins with the empirical
// probability that the best rival bid is below b, and costs b. Ending with no store costs a penalty
// far above any store's value, so the bid rises as the stores run out. The bid that maximises
// expected profit (store value minus price plus the value of what is left) is sealed and sent late.
func (d *Decider) planDP(v agent.AuctionView, r agent.Round, profit map[int]float64) (int64, float64) {
	me := v.Teams[v.Me]
	open := v.P.MaxStoresPerTeam - me.Stores
	start := float64(v.P.StartingBalance)
	if start <= 0 {
		start = 100000
	}
	step := math.Max(float64(v.P.MinBid), start/float64(maxInt(20, d.P.DPGrid)))
	C := int(float64(me.Cash) / step)
	if C < 1 {
		C = 1
	}
	res := d.P.DPReserve * start // cash kept for the first contracts after a purchase
	m := d.clearing(v)
	// win probability per tier and bid level j (bid = j*step, j >= 1; bid 1 coin for j = 0)
	bidAt := func(j int) float64 {
		if j == 0 {
			return float64(v.P.MinBid)
		}
		return float64(j) * step
	}
	var pw [2][]float64
	for t := 0; t < 2; t++ {
		pw[t] = make([]float64, C+1)
		for j := 0; j <= C; j++ {
			pw[t][j] = m.win(t, bidAt(j))
		}
	}
	maxV := 0.0
	for _, p := range profit {
		maxV = math.Max(maxV, p)
	}
	pen := d.P.DPPenalty
	if pen <= 0 {
		pen = 3
	}
	pen *= maxV
	cashOf := func(c int) float64 { return float64(c) * step }
	N := len(v.Remaining)
	// W[k][c]: expected value with k open slots and c cash steps, n rounds to go
	W := make([][]float64, open+1)
	nxt := make([][]float64, open+1)
	for k := range W {
		W[k] = make([]float64, C+1)
		nxt[k] = make([]float64, C+1)
		if me.Stores == 0 && k == open {
			for c := range W[k] {
				W[k][c] = -pen
			}
		}
	}
	type st struct {
		v float64
		t int
	}
	rem := make([]st, 0, N)
	for _, s := range v.Remaining {
		rem = append(rem, st{profit[s], tierOf(v, s)})
	}
	// best bid against a continuation table: returns value and bid level (-1 = no bid)
	best := func(val float64, t int, k, c int, W [][]float64) (float64, int) {
		bv, bj := W[k][c], -1
		for j := 0; j <= c; j++ {
			b := bidAt(j)
			left := cashOf(c) - b
			if left < res && !(me.Stores == 0 && k == open && left >= 0) {
				break
			}
			cj := int((cashOf(c) - b) / step)
			if cj < 0 {
				break
			}
			p := pw[t][j]
			x := p*(val-b+W[k-1][cj]) + (1-p)*W[k][c]
			if x > bv {
				bv, bj = x, j
			}
		}
		return bv, bj
	}
	for n := 1; n <= N; n++ {
		for k := 0; k <= open; k++ {
			for c := 0; c <= C; c++ {
				if k == 0 {
					nxt[k][c] = W[k][c]
					continue
				}
				sum := 0.0
				for _, s := range rem {
					x, _ := best(s.v, s.t, k, c, W)
					sum += x
				}
				nxt[k][c] = sum / float64(len(rem))
			}
		}
		W, nxt = nxt, W
	}
	val, j := best(profit[r.Store], tierOf(v, r.Store), open, C, W)
	if j < 0 {
		return 0, val
	}
	b := bidAt(j)
	if j > 0 {
		b += float64(d.rng.Intn(int(math.Max(1, step/4)))) // off the round numbers rivals like to bid
	}
	if b > float64(me.Cash) {
		b = float64(me.Cash)
	}
	return int64(b), val
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
