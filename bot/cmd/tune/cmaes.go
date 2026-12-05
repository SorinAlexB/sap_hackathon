package main

import (
	"math"
	"math/rand"
	"sort"

	"spicerush/agent/twinbot"
)

// CMA is a separable (diagonal-covariance) CMA-ES (Ros & Hansen 2008), minimising over [0,1]^n.
type CMA struct {
	n, lambda, mu        int
	w                    []float64
	mueff, cs, ds, cc    float64
	c1, cmu, chiN, sigma float64
	mean, C, ps, pc      []float64
	gen                  int
	rng                  *rand.Rand
}

// NewCMA starts at x0 with step size sigma and lambda candidates per generation.
func NewCMA(x0 []float64, sigma float64, lambda int, seed int64) *CMA {
	n := len(x0)
	c := &CMA{n: n, lambda: lambda, mu: lambda / 2, sigma: sigma, rng: rand.New(rand.NewSource(seed))}
	c.mean = append([]float64(nil), x0...)
	c.C, c.ps, c.pc = make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range c.C {
		c.C[i] = 1
	}
	sum, sum2 := 0.0, 0.0
	for i := 0; i < c.mu; i++ {
		wi := math.Log(float64(c.mu)+0.5) - math.Log(float64(i+1))
		c.w = append(c.w, wi)
		sum += wi
	}
	for i := range c.w {
		c.w[i] /= sum
		sum2 += c.w[i] * c.w[i]
	}
	c.mueff = 1 / sum2
	fn := float64(n)
	c.cs = (c.mueff + 2) / (fn + c.mueff + 5)
	c.ds = 1 + c.cs + 2*math.Max(0, math.Sqrt((c.mueff-1)/(fn+1))-1)
	c.cc = (4 + c.mueff/fn) / (fn + 4 + 2*c.mueff/fn)
	c.c1 = 2 / ((fn+1.3)*(fn+1.3) + c.mueff)
	c.cmu = math.Min(1-c.c1, 2*(c.mueff-2+1/c.mueff)/((fn+2)*(fn+2)+c.mueff))
	sep := (fn + 2) / 3 // separable variant: faster diagonal learning
	c.c1, c.cmu = math.Min(1, c.c1*sep), math.Min(1-c.c1*sep, c.cmu*sep)
	c.chiN = math.Sqrt(fn) * (1 - 1/(4*fn) + 1/(21*fn*fn))
	return c
}

// Ask samples lambda candidates, clipped to [0,1].
func (c *CMA) Ask() [][]float64 {
	xs := make([][]float64, c.lambda)
	for k := range xs {
		x := make([]float64, c.n)
		for i := range x {
			x[i] = math.Min(1, math.Max(0, c.mean[i]+c.sigma*math.Sqrt(c.C[i])*c.rng.NormFloat64()))
		}
		xs[k] = x
	}
	return xs
}

// Tell updates the distribution from the candidates' losses (lower is better).
func (c *CMA) Tell(xs [][]float64, losses []float64) {
	idx := make([]int, len(xs))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return losses[idx[a]] < losses[idx[b]] })
	yw := make([]float64, c.n)
	ys := make([][]float64, c.mu)
	for r := 0; r < c.mu; r++ {
		y := make([]float64, c.n)
		for i := range y {
			y[i] = (xs[idx[r]][i] - c.mean[i]) / c.sigma
			yw[i] += c.w[r] * y[i]
		}
		ys[r] = y
	}
	norm := 0.0
	for i := range c.mean {
		c.mean[i] += c.sigma * yw[i]
		c.ps[i] = (1-c.cs)*c.ps[i] + math.Sqrt(c.cs*(2-c.cs)*c.mueff)*yw[i]/math.Sqrt(c.C[i])
		norm += c.ps[i] * c.ps[i]
	}
	norm = math.Sqrt(norm)
	c.gen++
	hsig := 0.0
	if norm/math.Sqrt(1-math.Pow(1-c.cs, 2*float64(c.gen))) < (1.4+2/(float64(c.n)+1))*c.chiN {
		hsig = 1
	}
	for i := range c.C {
		c.pc[i] = (1-c.cc)*c.pc[i] + hsig*math.Sqrt(c.cc*(2-c.cc)*c.mueff)*yw[i]
		rmu := 0.0
		for r := 0; r < c.mu; r++ {
			rmu += c.w[r] * ys[r][i] * ys[r][i]
		}
		c.C[i] = (1-c.c1-c.cmu)*c.C[i] + c.c1*(c.pc[i]*c.pc[i]+(1-hsig)*c.cc*(2-c.cc)*c.C[i]) + c.cmu*rmu
		c.C[i] = math.Max(1e-12, c.C[i])
	}
	c.sigma *= math.Exp((c.cs / c.ds) * (norm/c.chiN - 1))
	c.sigma = math.Min(c.sigma, 0.5)
}

// Mean is the current best estimate.
func (c *CMA) Mean() []float64 { return append([]float64(nil), c.mean...) }

// ---- parameter encoding: every tuned parameter mapped to [0,1] by its range ----

type dim struct {
	lo, hi float64
	isInt  bool
	get    func(p *twinbot.Params) float64
	set    func(p *twinbot.Params, v float64)
}

var dims = []dim{
	{0.5, 6, false, func(p *twinbot.Params) float64 { return p.Auction.Aggr }, func(p *twinbot.Params, v float64) { p.Auction.Aggr = v }},
	{0, 0.3, false, func(p *twinbot.Params) float64 { return p.Auction.PriorCover }, func(p *twinbot.Params, v float64) { p.Auction.PriorCover = v }},
	{0.5, 1, false, func(p *twinbot.Params) float64 { return p.Auction.CoverQ }, func(p *twinbot.Params, v float64) { p.Auction.CoverQ = v }},
	{0.5, 1, false, func(p *twinbot.Params) float64 { return p.Auction.MaxFrac }, func(p *twinbot.Params, v float64) { p.Auction.MaxFrac = v }},
	{1, 4, true, func(p *twinbot.Params) float64 { return float64(p.Auction.DNQMargin) }, func(p *twinbot.Params, v float64) { p.Auction.DNQMargin = int(v) }},
	{3, 15, false, func(p *twinbot.Params) float64 { return p.Auction.ReserveTicks }, func(p *twinbot.Params, v float64) { p.Auction.ReserveTicks = v }},
	{0, 1, false, func(p *twinbot.Params) float64 { return p.Auction.MustWinEase }, func(p *twinbot.Params, v float64) { p.Auction.MustWinEase = v }},
	{100, 800, true, func(p *twinbot.Params) float64 { return float64(p.Pricing.Horizon) }, func(p *twinbot.Params, v float64) { p.Pricing.Horizon = int(v) }},
	{1, 6, true, func(p *twinbot.Params) float64 { return float64(p.Pricing.Every) }, func(p *twinbot.Params, v float64) { p.Pricing.Every = int(v) }},
	{0, 1, false, func(p *twinbot.Params) float64 { return p.Pricing.RivalWeight }, func(p *twinbot.Params, v float64) { p.Pricing.RivalWeight = v }},
	{0, 0.1, false, func(p *twinbot.Params) float64 { return p.Pricing.MinMargin }, func(p *twinbot.Params, v float64) { p.Pricing.MinMargin = v }},
	{0.3, 2, false, func(p *twinbot.Params) float64 { return p.Supply.BufferTicks }, func(p *twinbot.Params, v float64) { p.Supply.BufferTicks = v }},
	{5, 60, true, func(p *twinbot.Params) float64 { return float64(p.Supply.DurCap) }, func(p *twinbot.Params, v float64) { p.Supply.DurCap = int(v) }},
	{0, 0.2, false, func(p *twinbot.Params) float64 { return p.Supply.ReserveFrac }, func(p *twinbot.Params, v float64) { p.Supply.ReserveFrac = v }},
	{0, 0.6, false, func(p *twinbot.Params) float64 { return p.Supply.GapOverbid }, func(p *twinbot.Params, v float64) { p.Supply.GapOverbid = v }},
}

// auctionDims tunes the auction only (--dims auction): the trading side is held fixed.
var auctionDims = []dim{
	{0.5, 6, false, func(p *twinbot.Params) float64 { return p.Auction.Aggr }, func(p *twinbot.Params, v float64) { p.Auction.Aggr = v }},
	{0.5, 1, false, func(p *twinbot.Params) float64 { return p.Auction.CoverQ }, func(p *twinbot.Params, v float64) { p.Auction.CoverQ = v }},
	{0.5, 1, false, func(p *twinbot.Params) float64 { return p.Auction.MaxFrac }, func(p *twinbot.Params, v float64) { p.Auction.MaxFrac = v }},
	{0, 4, true, func(p *twinbot.Params) float64 { return float64(p.Auction.DNQMargin) }, func(p *twinbot.Params, v float64) { p.Auction.DNQMargin = int(v) }},
	{2, 15, false, func(p *twinbot.Params) float64 { return p.Auction.ReserveTicks }, func(p *twinbot.Params, v float64) { p.Auction.ReserveTicks = v }},
	{0, 1, false, func(p *twinbot.Params) float64 { return p.Auction.MustWinEase }, func(p *twinbot.Params, v float64) { p.Auction.MustWinEase = v }},
	{0.2, 2, false, func(p *twinbot.Params) float64 { return p.Auction.RhoPrior }, func(p *twinbot.Params, v float64) { p.Auction.RhoPrior = v }},
	{0, 1, false, func(p *twinbot.Params) float64 { return p.Auction.SlotW }, func(p *twinbot.Params, v float64) { p.Auction.SlotW = v }},
	{0.5, 1.2, false, func(p *twinbot.Params) float64 { return lw(p.Auction.LaterW) }, func(p *twinbot.Params, v float64) { p.Auction.LaterW = v }},
	{0.2, 2.5, false, func(p *twinbot.Params) float64 { return hiPrior(p) }, func(p *twinbot.Params, v float64) { p.Auction.RhoHiPrior = v }},
	{0, 1, false, func(p *twinbot.Params) float64 { return b2f(p.Auction.TierRho) }, func(p *twinbot.Params, v float64) { p.Auction.TierRho = v >= 0.5 }},
}

func lw(x float64) float64 {
	if x <= 0 {
		return 1
	}
	return x
}
func hiPrior(p *twinbot.Params) float64 {
	if p.Auction.RhoHiPrior <= 0 {
		return p.Auction.RhoPrior
	}
	return p.Auction.RhoHiPrior
}
func b2f(b bool) float64 {
	if b {
		return 0.75
	}
	return 0.25
}

func encode(p twinbot.Params) []float64 {
	x := make([]float64, len(dims))
	for i, d := range dims {
		x[i] = math.Min(1, math.Max(0, (d.get(&p)-d.lo)/(d.hi-d.lo)))
	}
	return x
}

func decode(x []float64) twinbot.Params {
	p := twinbot.DefaultParams()
	for i, d := range dims {
		v := d.lo + x[i]*(d.hi-d.lo)
		if d.isInt {
			v = math.Round(v)
		}
		d.set(&p, v)
	}
	return p
}
