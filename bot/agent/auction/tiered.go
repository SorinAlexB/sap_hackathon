package auction

import (
	"math"
	"sort"

	"spicerush/agent"
)

// Tiered auction (v5).
//
// What the live games with v4 showed (game 20 and the next one, 19 teams, 40 stores):
//   - Store profit follows the population a store can expect: sum over its zones of pop / stores in
//     the zone. Two-zone stores (expected 230-330) earned 1.0-1.45M, one-zone stores (118-194)
//     0.38-0.8M. Every top-6 team owned exactly one big store.
//   - v4 valued stores with the v3 model and an opportunity cost of "a better store later" that was
//     larger than almost every store's value, so its ceiling was negative on all the big stores. The
//     DNQ guard then fired from round 9 (it assumed every rival fills both slots, but 5-9 stores went
//     unsold) and the "cover" learned from earlier games (36-57k) made it pay 35-74k for one-zone
//     stores nobody else wanted, while four two-zone stores went unsold.
//
// The tiered policy keeps one simple plan, the one the leaders play:
//   - big stores (top BigQ of the map by expected population): one late shot of most of our cash,
//     until we own one;
//   - every other store: only a small last-second bid (at most SmallFrac of the starting cash,
//     scaled by the store's value), and only if it leaves a slot for a big store - or we already
//     own one, or no big store is left;
//   - the DNQ guard fires only when the storeless rivals could really take every remaining store.

// storeValue is the expected customers of store s: each zone's population split over the stores
// that will compete for it - owned stores count 1, stores still to be auctioned count qOwn (the
// chance they get bought), stores whose round closed unsold count 0 - reduced when the shelf is
// too small to hold 1.5 ticks of the sales those customers bring.
func storeValue(v agent.WorldView, s int, pending map[int]bool, qOwn float64) float64 {
	st := v.Stores[s]
	pop := 0.0
	for _, z := range st.Zones {
		n := 1.0 // s itself
		for _, j := range v.Zones[z].Stores {
			switch {
			case j == s:
			case v.Stores[j].Owner >= 0:
				n++
			case pending[j]:
				n += qOwn
			}
		}
		pop += float64(v.Zones[z].Pop) / n
	}
	sales := pop * v.P.DPC * 0.5 // willing demand near half the reservation price
	if sales > 0 && st.Shelf > 0 {
		pop *= math.Min(1, float64(st.Shelf)/(1.5*sales))
	}
	return pop
}

func quantile(xs []float64, q float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	i := int(math.Round(q * float64(len(s)-1)))
	return s[i]
}

// tieredBid decides the single last-second shot of a round.
func (d *Decider) tieredBid(v agent.AuctionView, r agent.Round) []agent.Bid {
	me := v.Teams[v.Me]
	if me.Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me || d.tries > 0 {
		return nil
	}
	slack := 2 * 50
	if r.MsLeft > v.SafeMs+slack+d.P.ShotLeadMs {
		return nil
	}
	pending := map[int]bool{r.Store: true}
	for _, s := range v.Remaining {
		pending[s] = true
	}
	slots := 0
	for _, t := range v.Teams {
		if t.Cash >= v.P.MinBid && t.Stores < v.P.MaxStoresPerTeam {
			slots += v.P.MaxStoresPerTeam - t.Stores
		}
	}
	qOwn := math.Min(1, float64(slots)/float64(len(pending)))
	all := make([]float64, len(v.Stores))
	vals := make([]float64, 0, len(v.Stores))
	for s := range v.Stores {
		all[s] = storeValue(v.WorldView, s, pending, qOwn)
		vals = append(vals, all[s])
	}
	bigCut := quantile(vals, d.P.BigQ)
	minSmall := quantile(vals, d.P.SmallMinQ)
	val := all[r.Store]
	big := val >= bigCut

	ownBig := false
	for _, s := range v.OwnedBy(v.Me) {
		if all[s] >= bigCut {
			ownBig = true
		}
	}
	bigLeft := 0 // big stores still to be offered after this round
	for _, s := range v.Remaining {
		if all[s] >= bigCut {
			bigLeft++
		}
	}
	start := float64(v.P.StartingBalance)
	cash := float64(me.Cash)
	reserve := d.P.ReserveCap * start
	budget := cash - reserve

	// DNQ guard: storeless rivals could take every store that is left
	storeless := 0
	for i, t := range v.Teams {
		if i != v.Me && t.Stores == 0 && t.Cash >= v.P.MinBid {
			storeless++
		}
	}
	mustWin := me.Stores == 0 && len(v.Remaining)+1-storeless < d.P.DNQMargin

	var limit float64
	kind := "skip"
	switch {
	case mustWin:
		kind = "mustwin"
		limit = cash - math.Min(reserve, 0.25*cash)
		if len(v.Remaining) == 0 {
			limit = cash - 1
		}
	case big && (!ownBig || me.Stores == 0):
		kind = "big"
		limit = budget
		if me.Stores == 0 {
			limit -= d.P.SecondKeep * start // keep enough for a cheap second store
		}
	case big && ownBig:
		kind = "second-big"
		limit = budget
	case d.P.MidQ > 0 && me.Stores == 0 && val >= quantile(vals, d.P.MidQ):
		// a mid store (real games: ranks 9-13 earn ~1.0M, close to ranks 4-9, and sell for ~54k):
		// a medium shot, keeping cash for a cheap second store
		kind = "mid"
		limit = math.Min(budget, d.P.MidFrac*start*math.Min(1, val/math.Max(bigCut, 1)))
	default:
		// a small store: only a cheap grab, and only if it does not cost us the big store
		slotForBig := me.Stores == 0 || ownBig || bigLeft == 0
		if !slotForBig || val < minSmall {
			break
		}
		kind = "grab"
		limit = d.P.SmallFrac * start * math.Min(1, val/math.Max(bigCut, 1))
		if me.Stores == 0 && bigLeft == 0 && len(v.Remaining) < 6 {
			// no big store left and still storeless: a decent small store is worth more
			kind = "grab-late"
			limit = math.Max(limit, 0.5*budget)
		}
		limit = math.Min(limit, budget)
	}
	// Nobody can bid more than its cash, and cash does not grow during the auction: we never need
	// more than the richest rival that can still buy, plus 1 (game 67: a top-4 store went for 26k
	// in round 38 because the rich teams were done).
	richest := 0.0
	for i, t := range v.Teams {
		if i != v.Me && t.Stores < v.P.MaxStoresPerTeam {
			richest = math.Max(richest, float64(t.Cash))
		}
	}
	sure := richest + 1
	if d.P.RivalCap {
		if kind != "skip" {
			limit = math.Min(limit, math.Max(sure, float64(r.HighBid)+1))
		}
		// a sure win on a good store at a fair price, even if it is not a "big" one
		slot := me.Stores == 0 || ownBig || bigLeft == 0
		if kind != "mustwin" && slot && val >= minSmall && sure <= budget &&
			sure <= d.P.SureFrac*start*math.Min(1, val/math.Max(bigCut, 1)) && sure > limit {
			kind, limit = "sure", sure
		}
	}
	if d.Log != nil && d.loggedRound != r.ID+1 {
		d.loggedRound = r.ID + 1 // one row per round (the shot window is checked several times)
		d.Log("tiered", map[string]interface{}{"round": r.ID, "store": r.Store, "value": math.Round(val), "bigCut": math.Round(bigCut),
			"decision": kind, "limit": math.Round(limit), "richest": richest, "high": r.HighBid, "bigLeft": bigLeft, "storeless": storeless})
	}
	if kind == "skip" || limit < float64(v.P.MinBid) {
		return nil
	}
	amount := int64(limit) // grabs and must-win: one shot at the limit
	if (kind == "big" || kind == "second-big") && float64(amount) < sure {
		// most of the limit: late snipers bid 75-92k for these stores, and "high bid + cover"
		// would lose to them by a few hundred
		a := math.Max(float64(r.HighBid)+1+d.cover(limit), d.P.BigFloor*limit)
		amount = int64(math.Min(a, limit))
	}
	if amount <= r.HighBid || amount < v.P.MinBid {
		return nil
	}
	d.tries++
	d.lastBid = r.MsLeft
	return []agent.Bid{{RoundID: r.ID, Amount: amount}}
}
