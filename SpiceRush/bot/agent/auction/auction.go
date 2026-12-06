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
	Aggr         float64 // multiple of the observed late jump added on top of the high bid
	RhoPrior     float64 // prior for clearing price / reference price (expected price of later stores)
	PriorCover   float64 // cover as a share of the ceiling until 3 rounds have been observed
	CoverQ       float64 // quantile of observed late jumps used as cover
	DNQMargin    int     // enter must-win mode when rounds left minus rivals' open slots falls below this
	MCSamples    int     // random orders sampled for the opportunity cost
	CostDur      int     // contract length assumed for unit cost
	ReserveTicks float64 // working capital kept per owned store, in ticks of purchases
	MaxFrac      float64 // never bid more than this share of forecast profit
	ShotLeadMs   int     // fire the normal shot this much earlier than the last safe moment
	MustWinEase  float64 // 0 = must-win bids the hard cap; up to 1 = scale it down when the shortage is mild

	PacingRate float64 // first of two purchases keeps this share of the expected second-store price in hand
	Depletion  bool    // simulated rival purchases spend rival cash (later stores get cheaper)

	OverlapPenalty float64 // portfolio: discount a second store by this share of its value times its zone overlap with ours
	CrowdQ         float64 // >1: assume more of the unsold neighbours will be owned (crowded zones valued lower); 0 = 1

	// v4. Recorded 20-team games: every store earned 0.4-2M over 500 ticks while no store sold above
	// 91k, so the auction is a fight over cash, not value. The winners kept only ~8% of their cash.
	ReserveCap float64 // >0: total working-capital reserve at most this share of the starting balance
	ShotFloor  float64 // >0: the late shot bids at least this share of the round's ceiling (late snipers
	//                    outbid "high bid + cover"; a leader cannot raise)
	// v5 tiered auction (tiered.go)
	Tiered         bool
	TieredMaxRatio float64 // use the tiered policy only while stores <= this x team slots
	BigQ           float64 // stores at or above this quantile of expected population are "big"
	BigFloor       float64 // a big-store shot bids at least this share of the limit
	SecondKeep     float64 // while storeless, keep this share of the starting cash for a cheap second store
	SmallFrac      float64 // most we pay for a small store, as a share of the starting cash
	SmallMinQ      float64 // small stores below this quantile are not worth a slot
	MidQ           float64 // while storeless, stores at or above this quantile (not big) get a medium shot (0 = off)
	MidFrac        float64 // the medium shot, as a share of the starting cash (scaled by value)
	RivalCap       bool    // never bid more than the richest rival that can still buy, plus 1
	SureFrac       float64 // take a sure win on a good store up to this share of the starting cash
	MarketCost     bool    // value stores at the drill price that clears expected market demand (not the
	//                 cheapest list price), scaled by the share of demand the drills can supply at all.
	//                 Without it, spread-price and low-capacity maps are overvalued badly.
}

// DefaultParams are the starting values before tuning.
func DefaultParams() Params {
	// Aggr 4 from round-2 Task 2: +6.2% against late snipers, no effect when nobody bids late
	// MustWinEase 0.8 from round-2 Task 7: famine +47%/+36%, no store ever lost, unchanged elsewhere
	// Depletion from round-3 Task 4: +5.1% growth, 7 of 9 cells significantly better (64 paired games each)
	// ReserveCap 0.1 from the v4 simulator (cmd/sim, practice maps): +17% score, rank 4.8 -> 2.8
	// ShotFloor 0.4: +2.7% over 1.0 (bidding the whole ceiling overpays in uncontested rounds)
	// MarketCost: spread-price map -63% -> +54% vs v3.2, other maps unchanged
	return Params{Depletion: true, MustWinEase: 0.8, Aggr: 4, RhoPrior: 1, PriorCover: 0.05, CoverQ: 0.8, DNQMargin: 2, MCSamples: 48, CostDur: 12, ReserveTicks: 8, MaxFrac: 0.9,
		ReserveCap: 0.1, ShotFloor: 0.4, MarketCost: true,
		Tiered: true, TieredMaxRatio: 1.1, BigQ: 0.9, BigFloor: 0.85, SecondKeep: 0.03, SmallFrac: 0.06, SmallMinQ: 0.3, RivalCap: true, SureFrac: 0.3}
}

// Decider is the auction policy for one team.
type Decider struct {
	P   Params
	rng *rand.Rand

	planCash   int64 // our cash and store count when the current round was planned
	planStores int

	rho     float64
	seen    int             // closed rounds already folded into rho
	refAt   map[int]float64 // store -> reference price when its round opened
	round   int
	plan    roundPlan
	lastBid int // MsLeft at our last attempt in this round
	tries   int

	// late-jump model: how much the high bid rises after the moment we would shoot
	hbShot map[int]int64 // round id -> high bid at our shot time (or our own bid, if higher)
	jumps  []float64
	paid   []int64 // winning prices of closed rounds

	// Log receives one row per round decision when set.
	Log         func(kind string, fields map[string]interface{})
	loggedRound int // round+1 of the last tiered log row
}

type roundPlan struct {
	valid   bool
	amount  int64 // upper bound for a normal bid
	ceiling int64
	cover   float64
	mustWin bool
	hardCap int64
	danger  float64 // 0..1: how likely we end without a store if we lose this round
}

// New returns an auction policy.
func New(p Params, seed int64) *Decider {
	return &Decider{P: p, rng: rand.New(rand.NewSource(seed)), rho: p.RhoPrior, refAt: map[int]float64{}, round: -1,
		hbShot: map[int]int64{}}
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
	base := float64(v.MinListPrice())
	if d.P.MarketCost {
		if c, share := MarketSupply(v); distorted(base, c, share) {
			base = c
		}
	}
	return base * twin.CostPerDelivered(dur, true)
}

// distorted reports a market where the cheapest list price misleads: the drill that clears demand
// is at least 25% dearer, or the drills cannot supply 90% of demand. Ordinary maps (drills within
// ~20% of each other, ample capacity) keep the v3.2 valuation.
func distorted(minList, clearing, share float64) bool {
	return clearing >= 1.25*minList || share < 0.9
}

// MarketSupply estimates the list price of the drill that serves the last unit of the market's
// demand once the stores are owned, and the share of that demand all drills together can supply.
func MarketSupply(v agent.WorldView) (price float64, share float64) {
	if len(v.Suppliers) == 0 {
		return 0, 1
	}
	R := v.R()
	owned := 1.0
	if n := len(v.Stores); n > 0 {
		owned = math.Min(1, float64(len(v.Teams)*v.P.MaxStoresPerTeam)/float64(n))
	}
	pop := 0.0
	for _, z := range v.Zones {
		if len(z.Stores) > 0 {
			pop += float64(z.Pop) * math.Min(1, owned*float64(len(z.Stores))) // a zone buys once a store in it is owned
		}
	}
	order := append([]agent.SupplierInfo(nil), v.Suppliers...)
	sort.Slice(order, func(a, b int) bool { return order[a].Price < order[b].Price })
	totalCap := 0.0
	for _, d := range order {
		totalCap += float64(d.Cap)
	}
	c := float64(order[0].Price)
	demand := 0.0
	for it := 0; it < 3; it++ { // demand at the static price depends on the cost, and the cost on demand
		p := (R + c) / 2
		demand = pop * v.P.DPC * math.Max(0, 1-p/math.Max(R, 1))
		cum := 0.0
		c = float64(order[len(order)-1].Price)
		for _, d := range order {
			cum += float64(d.Cap)
			if cum >= demand {
				c = float64(d.Price)
				break
			}
		}
	}
	share = 1
	if demand > 0 && totalCap < demand {
		share = totalCap / demand
	}
	return c, share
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
	overlap float64
	pending map[int]bool
	ticks   float64
	share   float64 // share of demand the drills can supply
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
		cq := d.P.CrowdQ
		if cq <= 0 {
			cq = 1
		}
		q = math.Min(1, cq*float64(slots)/float64(len(pending)))
	}
	ticks := float64(v.P.PlayingTicks - 2)
	if ticks < 0 {
		ticks = 0
	}
	share := 1.0
	if d.P.MarketCost {
		if c, sh := MarketSupply(v.WorldView); distorted(float64(v.MinListPrice()), c, sh) {
			share = sh
		}
	}
	return &Valuer{v: v, c: d.unitCost(v.WorldView), qOwn: q, pending: pending, ticks: ticks, overlap: d.P.OverlapPenalty, share: share}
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
	value := (with - base) * va.ticks * va.share
	if va.overlap > 0 && len(owned) > 0 {
		// two stores in one zone are one correlated bet: discount by the share of the new store's
		// population that lies in zones we already serve
		ours := map[int]bool{}
		for _, o := range owned {
			for _, z := range va.v.Stores[o].Zones {
				ours[z] = true
			}
		}
		tot, shared := 0.0, 0.0
		for _, z := range va.v.Stores[s].Zones {
			tot += float64(va.v.Zones[z].Pop)
			if ours[z] {
				shared += float64(va.v.Zones[z].Pop)
			}
		}
		if tot > 0 {
			alone, _ := perTick(va.v.WorldView, s, map[int]bool{s: true}, va.pending, va.qOwn, va.c)
			value -= va.overlap * alone * va.ticks * shared / tot
		}
	}
	return value
}

// Sales is the expected units per tick of store s (for the cash reserve).
func (va *Valuer) Sales(s int) float64 {
	_, sold := perTick(va.v.WorldView, s, map[int]bool{s: true}, va.pending, va.qOwn, va.c)
	return sold * va.share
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
	sur, _ := d.laterOutlook(v, profit, ref, k, budget)
	return sur
}

// laterOutlook samples random orders of the stores still to come and returns the expected k-th best
// surplus we could still get (the opportunity cost of buying now) and the expected price of the best
// later store (what a second purchase would cost). With Depletion, each simulated rival purchase
// spends that rival's cash, so later stores get cheaper as rivals run out of money.
func (d *Decider) laterOutlook(v agent.AuctionView, profit, ref map[int]float64, k int, budget float64) (float64, float64) {
	if k < 1 || len(v.Remaining) == 0 {
		return 0, 0
	}
	type rival struct {
		cash  float64
		slots int
	}
	var rivals []rival
	for i, t := range v.Teams {
		if i == v.Me || t.Stores >= v.P.MaxStoresPerTeam || t.Cash < v.P.MinBid {
			continue
		}
		rivals = append(rivals, rival{float64(t.Cash), v.P.MaxStoresPerTeam - t.Stores})
	}
	n := d.P.MCSamples
	if n < 1 {
		n = 1
	}
	order := append([]int(nil), v.Remaining...)
	top := make([]float64, k)
	total, bestPrice := 0.0, 0.0
	rs := make([]rival, len(rivals))
	for it := 0; it < n; it++ {
		d.rng.Shuffle(len(order), func(a, b int) { order[a], order[b] = order[b], order[a] })
		for i := range top {
			top[i] = 0
		}
		topPrice := 0.0
		copy(rs, rivals)
		for _, s := range order {
			// the richest rival with a free slot sets the price (capped by its cash)
			ri := -1
			for j := range rs {
				if rs[j].slots > 0 && (ri < 0 || rs[j].cash > rs[ri].cash) {
					ri = j
				}
			}
			price := 0.0
			if ri >= 0 {
				price = math.Min(d.rho*ref[s], rs[ri].cash)
				if price > 0 {
					rs[ri].slots-- // a rival takes it unless we outbid
					if d.P.Depletion {
						rs[ri].cash -= price
					}
				}
			}
			if price+1 > budget {
				continue
			}
			sur := profit[s] - price
			if sur > top[0] {
				topPrice = price
			}
			for i := 0; i < k; i++ { // keep the k largest
				if sur > top[i] {
					sur, top[i] = top[i], sur
				}
			}
		}
		total += top[k-1]
		bestPrice += topPrice
	}
	return total / float64(n), bestPrice / float64(n)
}

// prepare computes the plan for a newly opened round.
func (d *Decider) prepare(v agent.AuctionView, r agent.Round) {
	d.plan = roundPlan{valid: true}
	me := v.Teams[v.Me]
	d.planCash, d.planStores = me.Cash, me.Stores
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
	if d.P.ReserveCap > 0 {
		reserve = math.Min(reserve, d.P.ReserveCap*float64(v.P.StartingBalance))
	}
	budget := float64(me.Cash) - reserve
	if budget < float64(v.P.MinBid) {
		budget = math.Min(float64(me.Cash), float64(v.P.MinBid))
	}
	later, secondPrice := d.laterOutlook(v, profit, ref, openSlots, budget)
	ceiling := math.Min(profit[r.Store]-later, d.P.MaxFrac*profit[r.Store])
	ceiling = math.Min(ceiling, budget)
	if openSlots >= 2 && d.P.PacingRate > 0 {
		// opportunity-cost markdown: keep part of the expected price of a second store in hand, so
		// the first purchase cannot leave us unable to buy a good second one
		ceiling = math.Min(ceiling, budget-d.P.PacingRate*secondPrice)
	}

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
	d.plan.ceiling = int64(math.Floor(math.Min(ceiling, float64(guaranteed))))
	d.plan.cover = d.cover(ceiling)
	d.plan.amount = int64(math.Floor(math.Min(ceiling, float64(guaranteed))))

	// DNQ guard: rivals could take every remaining store
	if me.Stores == 0 && len(v.Remaining)-rivalSlots < d.P.DNQMargin {
		d.plan.mustWin = true
		// without a store the working-capital reserve protects nothing: keep at most a quarter of
		// the cash for the first contracts and put the rest behind the store
		hard := float64(me.Cash) - math.Min(perStoreReserve, 0.25*float64(me.Cash))
		if len(v.Remaining) == 0 {
			hard = float64(me.Cash) - 1
		}
		if hard < float64(v.P.MinBid) {
			hard = float64(me.Cash)
		}
		d.plan.hardCap = int64(math.Min(hard, float64(guaranteed)))
		// danger: storeless rivals (plus us) competing for the stores left, this one included
		without := 1
		for i, t := range v.Teams {
			if i != v.Me && t.Stores == 0 && t.Cash >= v.P.MinBid {
				without++
			}
		}
		left := len(v.Remaining) + 1
		d.plan.danger = math.Max(0, math.Min(1, float64(without-left)/float64(left)))
		if len(v.Remaining) == 0 {
			d.plan.danger = 1
		}
	}
	if d.Log != nil {
		d.Log("auction", map[string]interface{}{"round": r.ID, "store": r.Store, "profit": math.Round(profit[r.Store]),
			"later": math.Round(later), "ref": math.Round(ref[r.Store]), "rho": math.Round(d.rho*1000) / 1000,
			"ceiling": d.plan.ceiling, "cover": math.Round(d.plan.cover), "mustWin": d.plan.mustWin, "hardCap": d.plan.hardCap,
			"budget": math.Round(budget), "jumps": len(d.jumps)})
	}
}

// Seed starts the policy from an earlier round's observations: late jumps and the clearing-price
// ratio. A seeded policy uses learned cover from the first round instead of the prior.
func (d *Decider) Seed(jumps []float64, rho float64) {
	d.jumps = append([]float64(nil), jumps...)
	if rho > 0 {
		d.rho = rho
	}
}

// Observed returns what this policy learned: late jumps, clearing-price ratio and prices paid.
func (d *Decider) Observed() ([]float64, float64, []int64) {
	return append([]float64(nil), d.jumps...), d.rho, append([]int64(nil), d.paid...)
}

// lateBidders reports whether any rival has raised a high bid after our shot time.
// mustAmount is the must-win bid: the hard cap, eased by MustWinEase when the danger is low.
func (d *Decider) mustAmount(pl roundPlan, highBid int64) int64 {
	a := int64(float64(pl.hardCap) * (1 - d.P.MustWinEase*(1-pl.danger)))
	if floor := highBid + 1 + int64(pl.cover); a < floor {
		a = floor
	}
	if a > pl.hardCap {
		a = pl.hardCap
	}
	return a
}

func (d *Decider) lateBidders() bool {
	for _, j := range d.jumps {
		if j > 0 {
			return true
		}
	}
	return false
}

// cover is how far above the visible high bid to bid: the CoverQ quantile of the late jumps
// observed so far (times Aggr), or a share of the ceiling before there is data.
func (d *Decider) cover(ceiling float64) float64 {
	if len(d.jumps) < 3 {
		return math.Max(1, d.P.PriorCover*ceiling)
	}
	s := append([]float64(nil), d.jumps...)
	sort.Float64s(s)
	q := s[int(d.P.CoverQ*float64(len(s)-1))]
	return math.Max(1, d.P.Aggr*q)
}

func (d *Decider) learn(v agent.AuctionView) {
	for ; d.seen < len(v.Closed); d.seen++ {
		c := v.Closed[d.seen]
		if c.Winner >= 0 {
			d.paid = append(d.paid, c.Price)
		}
		ref, ok := d.refAt[c.Store]
		if ok && ref > 0 && c.Winner >= 0 {
			ratio := math.Max(0.01, math.Min(3, float64(c.Price)/ref))
			d.rho = 0.7*d.rho + 0.3*ratio
		}
	}
}

// observeShot records the high bid at the moment we would shoot, and the jump after it when
// the round closes (closed rounds arrive in order; the open round id identifies them).
func (d *Decider) observeShot(v agent.AuctionView, r agent.Round) {
	if _, ok := d.hbShot[r.ID]; !ok && r.MsLeft <= v.SafeMs+100 {
		d.hbShot[r.ID] = r.HighBid
	}
}

func (d *Decider) closeShot(id int, c agent.ClosedRound, me int) {
	hb, ok := d.hbShot[id]
	if !ok {
		return
	}
	delete(d.hbShot, id)
	jump := 0.0
	if c.Winner != me && c.HighBid > hb {
		jump = float64(c.HighBid - hb)
	}
	d.jumps = append(d.jumps, jump)
}

// OnAuction returns at most one bid for the open round.
func (d *Decider) OnAuction(v agent.AuctionView) []agent.Bid {
	d.learn(v)
	if len(v.Open) == 0 {
		return nil
	}
	r := v.Open[0]
	if r.ID != d.round {
		if d.round >= 0 && len(v.Closed) > 0 {
			d.closeShot(d.round, v.Closed[len(v.Closed)-1], v.Me)
		}
		d.round, d.tries, d.lastBid = r.ID, 0, 1<<30
		d.prepare(v, r)
	} else if me := v.Teams[v.Me]; me.Cash != d.planCash || me.Stores != d.planStores {
		d.prepare(v, r) // our cash or store count changed (a late result or correction): re-plan the round
	}
	d.observeShot(v, r)
	if d.P.Tiered && float64(len(v.Stores)) <= d.P.TieredMaxRatio*float64(v.P.MaxStoresPerTeam*len(v.Teams)) {
		// stores are scarce (the practice maps and live games: ~1 store per team slot): one big
		// store late and cheap extras. On store-rich maps the v4 value bidding does better.
		return d.tieredBid(v, r)
	}
	pl := d.plan
	if v.Teams[v.Me].Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me {
		return nil
	}
	slack := 2 * 50 // two time slices
	final := r.MsLeft <= v.SafeMs+slack+d.P.ShotLeadMs
	if pl.mustWin && d.lateBidders() {
		// Rivals bid after our shot time. Leading early is a trap (a leader cannot raise, and a
		// sniper only has to beat a visible bid by 1), so make one shot at the last safe moment,
		// too late to be seen, with everything we can put behind a store.
		if !final || d.tries > 0 || pl.hardCap <= r.HighBid {
			return nil
		}
		d.tries++
		d.lastBid = r.MsLeft
		return []agent.Bid{{RoundID: r.ID, Amount: d.mustAmount(pl, r.HighBid)}}
	}
	if pl.mustWin {
		// start early, escalate after each cooldown, go to the hard cap on the last safe shot
		start := 3000
		if r.MsLeft > start && !final {
			return nil
		}
		if d.lastBid-r.MsLeft < v.P.BidCooldownMs+100 && d.tries > 0 {
			return nil
		}
		// start cheap just above the visible high bid and escalate; if we are still not leading at
		// the last safe shot, bid the hard cap: ending the auction without a store is the one
		// outcome the scoring cannot recover from. We only pay it when someone contests us.
		cover := pl.cover
		for i := 0; i < d.tries; i++ {
			cover *= 2
		}
		amount := r.HighBid + 1 + int64(cover)
		if r.MsLeft <= v.SafeMs+slack+v.P.BidCooldownMs {
			amount = d.mustAmount(pl, r.HighBid)
		}
		if amount > pl.hardCap {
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
	// one late shot: the visible high bid plus cover for a rival bidding after us, never above the ceiling
	amount := r.HighBid + 1 + int64(pl.cover)
	if d.P.ShotFloor > 0 {
		if f := int64(d.P.ShotFloor * float64(pl.amount)); f > amount {
			amount = f
		}
	}
	if amount > pl.amount {
		amount = pl.amount
	}
	if amount <= r.HighBid || amount < v.P.MinBid {
		return nil
	}
	d.tries++
	d.lastBid = r.MsLeft
	return []agent.Bid{{RoundID: r.ID, Amount: amount}}
}
