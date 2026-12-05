// Package auction values stores and decides bids: forecast profit, budget-clearing
// reference prices, opportunity cost of later stores, one late bid, and a hard guard
// against ending the auction without a store.
package auction

import (
	"math"
	"math/rand"
	"sort"

	"spicerush/agent"
	"spicerush/twin"
)

// Params tune the auction policy.
type Params struct {
	Aggr         float64 // bid this multiple of what the field has been paying (rho x reference price)
	RhoPrior     float64 // prior for clearing price / reference price
	DNQMargin    int     // enter must-win mode when rounds left minus rivals' open slots falls below this
	MCSamples    int     // random orders sampled for the opportunity cost
	CostDur      int     // contract length assumed for unit cost
	ReserveTicks float64 // working capital kept per owned store, in ticks of purchases
	MaxFrac      float64 // never bid more than this share of forecast profit
}

// DefaultParams are the starting values before tuning.
func DefaultParams() Params {
	return Params{Aggr: 1.25, RhoPrior: 1, DNQMargin: 2, MCSamples: 48, CostDur: 12, ReserveTicks: 8, MaxFrac: 0.9}
}

// Decider is the auction policy for one team.
type Decider struct {
	P   Params
	rng *rand.Rand

	rho     float64
	seen    int             // closed rounds already folded into rho
	refAt   map[int]float64 // store -> reference price when its round opened
	round   int
	plan    roundPlan
	lastBid int // MsLeft at our last attempt in this round
	tries   int
}

type roundPlan struct {
	valid   bool
	amount  int64
	ceiling int64
	mustWin bool
	hardCap int64
}

// New returns an auction policy.
func New(p Params, seed int64) *Decider {
	return &Decider{P: p, rng: rand.New(rand.NewSource(seed)), rho: p.RhoPrior, refAt: map[int]float64{}, round: -1}
}

// unitCost is the assumed replacement cost per unit.
func (d *Decider) unitCost(v agent.WorldView) float64 {
	dur := twin.MaxDuration(v.P)
	if d.P.CostDur > 0 && d.P.CostDur < dur {
		dur = d.P.CostDur
	}
	if dur < 3 {
		dur = 3
	}
	return float64(v.MinListPrice()) * twin.CostPerDelivered(dur, true)
}

// perTick is the expected profit per tick and units sold of store s for team me, assuming the
// stores in mine are ours and every not-yet-auctioned store is owned with probability qOwn.
func perTick(v agent.WorldView, s int, mine map[int]bool, pending map[int]bool, qOwn, c float64) (float64, float64) {
	st := v.Stores[s]
	R := v.R()
	pools := make([]int, len(st.Zones))
	for i, zi := range st.Zones {
		mass := st.Rating
		for _, j := range v.Zones[zi].Stores {
			if j == s {
				continue
			}
			o := v.Stores[j]
			switch {
			case o.Owner >= 0 || mine[j]:
				mass += o.Rating
			case pending[j]:
				mass += qOwn * o.Rating
			}
		}
		cust := float64(v.Zones[zi].Pop) * st.Rating / mass
		pools[i] = int(math.Floor(cust*v.P.DPC + 0.5))
	}
	p, sold := agent.BestStaticPrice(pools, R, c, st.Shelf)
	return (float64(p) - c) * float64(sold), float64(sold)
}

// Valuer computes store profits for one auction state.
type Valuer struct {
	v       agent.AuctionView
	c       float64
	qOwn    float64
	pending map[int]bool
	ticks   float64
}

// NewValuer prepares valuation for the current auction state.
func (d *Decider) NewValuer(v agent.AuctionView) *Valuer {
	pending := map[int]bool{}
	for _, s := range v.Remaining {
		pending[s] = true
	}
	for _, r := range v.Open {
		pending[r.Store] = true
	}
	slots := 0
	for _, t := range v.Teams {
		if t.Cash >= v.P.MinBid && t.Stores < v.P.MaxStoresPerTeam {
			slots += v.P.MaxStoresPerTeam - t.Stores
		}
	}
	q := 1.0
	if len(pending) > 0 {
		q = math.Min(1, float64(slots)/float64(len(pending)))
	}
	ticks := float64(v.P.PlayingTicks - 2)
	if ticks < 0 {
		ticks = 0
	}
	return &Valuer{v: v, c: d.unitCost(v.WorldView), qOwn: q, pending: pending, ticks: ticks}
}

// Profit is the forecast game profit of adding store s to the stores team already owns.
func (va *Valuer) Profit(s int, team int) float64 {
	mine := map[int]bool{}
	var owned []int
	if team >= 0 {
		owned = va.v.OwnedBy(team)
	}
	for _, o := range owned {
		mine[o] = true
	}
	base := 0.0
	for _, o := range owned {
		p, _ := perTick(va.v.WorldView, o, mine, va.pending, va.qOwn, va.c)
		base += p
	}
	mine[s] = true
	with := 0.0
	for o := range mine {
		p, _ := perTick(va.v.WorldView, o, mine, va.pending, va.qOwn, va.c)
		with += p
	}
	return (with - base) * va.ticks
}

// Sales is the expected units per tick of store s (for the cash reserve).
func (va *Valuer) Sales(s int) float64 {
	_, sold := perTick(va.v.WorldView, s, map[int]bool{s: true}, va.pending, va.qOwn, va.c)
	return sold
}

// ReferencePrices are budget-clearing prices for the stores still to be sold:
// surplus over the first store that will be left unowned, scaled so total spend fits total cash.
func ReferencePrices(v agent.AuctionView, profit map[int]float64, reserve float64) map[int]float64 {
	slots := 0
	cash := 0.0
	for _, t := range v.Teams {
		if t.Stores < v.P.MaxStoresPerTeam && t.Cash >= v.P.MinBid {
			slots += v.P.MaxStoresPerTeam - t.Stores
			cash += math.Max(0, float64(t.Cash)-reserve)
		}
	}
	type sp struct {
		s int
		p float64
	}
	var list []sp
	for s, p := range profit {
		list = append(list, sp{s, p})
	}
	sort.Slice(list, func(a, b int) bool {
		if list[a].p != list[b].p {
			return list[a].p > list[b].p
		}
		return list[a].s < list[b].s
	})
	marginal := 0.0
	if slots < len(list) {
		marginal = list[slots].p
	}
	sum := 0.0
	for i, e := range list {
		if i < slots {
			sum += math.Max(0, e.p-marginal)
		}
	}
	mu := 1.0
	if sum > cash && sum > 0 {
		mu = cash / sum
	}
	ref := map[int]float64{}
	for _, e := range list {
		ref[e.s] = mu * math.Max(0, e.p-marginal)
	}
	return ref
}

// laterSurplus estimates the k-th best surplus (profit minus price) we could still get from
// the stores that come after this round, over random orders.
func (d *Decider) laterSurplus(v agent.AuctionView, profit, ref map[int]float64, k int, budget float64) float64 {
	if k < 1 || len(v.Remaining) == 0 {
		return 0
	}
	rivalSlots, rich := 0, 0.0
	for i, t := range v.Teams {
		if i == v.Me || t.Stores >= v.P.MaxStoresPerTeam || t.Cash < v.P.MinBid {
			continue
		}
		rivalSlots += v.P.MaxStoresPerTeam - t.Stores
		rich = math.Max(rich, float64(t.Cash))
	}
	n := d.P.MCSamples
	if n < 1 {
		n = 1
	}
	order := append([]int(nil), v.Remaining...)
	top := make([]float64, k)
	total := 0.0
	for it := 0; it < n; it++ {
		d.rng.Shuffle(len(order), func(a, b int) { order[a], order[b] = order[b], order[a] })
		for i := range top {
			top[i] = 0
		}
		slots := rivalSlots
		for _, s := range order {
			price := 0.0
			if slots > 0 {
				price = math.Min(d.rho*ref[s], rich)
				if price > 0 {
					slots-- // a rival takes it unless we outbid
				}
			}
			if price+1 > budget {
				continue
			}
			sur := profit[s] - price
			for i := 0; i < k; i++ { // keep the k largest
				if sur > top[i] {
					sur, top[i] = top[i], sur
				}
			}
		}
		total += top[k-1]
	}
	return total / float64(n)
}

// prepare computes the plan for a newly opened round.
func (d *Decider) prepare(v agent.AuctionView, r agent.Round) {
	d.plan = roundPlan{valid: true}
	me := v.Teams[v.Me]
	openSlots := v.P.MaxStoresPerTeam - me.Stores
	if openSlots <= 0 {
		return
	}
	va := d.NewValuer(v)
	profit := map[int]float64{}
	for _, s := range v.Remaining {
		profit[s] = va.Profit(s, v.Me)
	}
	profit[r.Store] = va.Profit(r.Store, v.Me)
	// profits from a neutral point of view drive the market's reference prices
	neutral := map[int]float64{}
	for s := range profit {
		neutral[s] = va.Profit(s, -1)
	}
	perStoreReserve := d.P.ReserveTicks * va.Sales(r.Store) * float64(v.MinListPrice())
	ref := ReferencePrices(v, neutral, perStoreReserve)
	d.refAt[r.Store] = ref[r.Store]

	reserve := perStoreReserve * float64(me.Stores+1)
	budget := float64(me.Cash) - reserve
	if budget < float64(v.P.MinBid) {
		budget = math.Min(float64(me.Cash), float64(v.P.MinBid))
	}
	later := d.laterSurplus(v, profit, ref, openSlots, budget)
	ceiling := math.Min(profit[r.Store]-later, d.P.MaxFrac*profit[r.Store])
	ceiling = math.Min(ceiling, budget)

	rivalSlots, rich := 0, int64(0)
	for i, t := range v.Teams {
		if i == v.Me || t.Stores >= v.P.MaxStoresPerTeam || t.Cash < v.P.MinBid {
			continue
		}
		rivalSlots += v.P.MaxStoresPerTeam - t.Stores
		if t.Cash > rich {
			rich = t.Cash
		}
	}
	guaranteed := rich + 1
	if rivalSlots == 0 {
		guaranteed = v.P.MinBid
	}
	market := d.P.Aggr*d.rho*ref[r.Store] + 1
	amount := math.Min(math.Min(ceiling, float64(guaranteed)), market)
	d.plan.ceiling = int64(math.Floor(math.Min(ceiling, float64(guaranteed))))
	d.plan.amount = int64(math.Floor(amount))

	// DNQ guard: rivals could take every remaining store
	if me.Stores == 0 && len(v.Remaining)-rivalSlots < d.P.DNQMargin {
		d.plan.mustWin = true
		hard := float64(me.Cash) - perStoreReserve
		if len(v.Remaining) == 0 {
			hard = float64(me.Cash) - 1
		}
		if hard < float64(v.P.MinBid) {
			hard = float64(me.Cash)
		}
		d.plan.hardCap = int64(math.Min(hard, float64(guaranteed)))
		if d.plan.amount < v.P.MinBid {
			d.plan.amount = v.P.MinBid
		}
	}
}

func (d *Decider) learn(v agent.AuctionView) {
	for ; d.seen < len(v.Closed); d.seen++ {
		c := v.Closed[d.seen]
		ref, ok := d.refAt[c.Store]
		if !ok || ref <= 0 || c.Winner < 0 {
			continue
		}
		ratio := math.Max(0.1, math.Min(3, float64(c.Price)/ref))
		d.rho = 0.7*d.rho + 0.3*ratio
	}
}

// OnAuction returns at most one bid for the open round.
func (d *Decider) OnAuction(v agent.AuctionView) []agent.Bid {
	d.learn(v)
	if len(v.Open) == 0 {
		return nil
	}
	r := v.Open[0]
	if r.ID != d.round {
		d.round, d.tries, d.lastBid = r.ID, 0, 1<<30
		d.prepare(v, r)
	}
	pl := d.plan
	if v.Teams[v.Me].Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me {
		return nil
	}
	slack := 2 * 50 // two time slices
	final := r.MsLeft <= v.SafeMs+slack
	if pl.mustWin {
		// start early, escalate after each cooldown, go to the hard cap on the last safe shot
		start := 3000
		if r.MsLeft > start && !final {
			return nil
		}
		if d.lastBid-r.MsLeft < v.P.BidCooldownMs+100 && d.tries > 0 {
			return nil
		}
		amount := pl.amount
		for i := 0; i < d.tries; i++ {
			amount = amount*3/2 + 1
		}
		if amount <= r.HighBid {
			amount = r.HighBid + 1 + r.HighBid/4
		}
		lastShot := r.MsLeft <= v.SafeMs+slack+v.P.BidCooldownMs
		if lastShot || amount > pl.hardCap {
			amount = pl.hardCap
		}
		if amount <= r.HighBid || amount < v.P.MinBid {
			return nil
		}
		d.tries++
		d.lastBid = r.MsLeft
		return []agent.Bid{{RoundID: r.ID, Amount: amount}}
	}
	if !final || d.tries > 0 {
		return nil
	}
	amount := pl.amount
	if amount <= r.HighBid {
		amount = r.HighBid + 1
	}
	if amount > pl.ceiling || amount < v.P.MinBid {
		return nil
	}
	d.tries++
	d.lastBid = r.MsLeft
	return []agent.Bid{{RoundID: r.ID, Amount: amount}}
}
