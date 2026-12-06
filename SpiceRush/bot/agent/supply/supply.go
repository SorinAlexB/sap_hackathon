// Package supply plans supplier contracts: rolling contracts cancelled one tick before
// expiry, renewed with one tick of overlap, sized to expected sales plus a shelf buffer.
package supply

import (
	"math"
	"sort"

	"spicerush/agent"
	"spicerush/twin"
)

// Params tune the supply policy.
type Params struct {
	BufferTicks float64 // target stock after shopping, in ticks of expected sales
	DurCap      int     // longest contract we sign (0 = server maximum)
	MinDur      int     // shortest contract worth signing
	ReserveFrac float64 // share of cash never committed to one contract
	Overbid     float64 // 0..1: how far to bid above list towards the clearing drill's price when contested
	CancelEarly bool    // cancel one tick before expiry (refund counts one tick more than deliveries left)
	MinCap      int     // sign nothing when the server's contract cap is below this (2-tick contracts cost 2x per unit)
	GapOverbid  float64 // on a contested drill at least 20% cheaper than the next one, offer this share of the gap
	ShareBudget bool    // split the cash between stores by expected sales (instead of first store first)
	EmptyCancel bool    // cancel a queued contract after one tick when the store is empty

	// v4. Keep our place at the cheap drills. A renewal used to go only to drills with free capacity
	// right now; our own expiring/cancelled contract frees its capacity only after the order is
	// placed, so rivals' queued orders took the cheap drill and we drifted to the expensive ones
	// (simulated: 85% of our volume at 22 while 18/19 were held by rivals). With KeepSlot the capacity
	// we release this tick is credited to our own renewal at the same drill, which is queued with
	// RenewBump above list so it activates before rivals queued at list price.
	KeepSlot  bool
	RenewBump int64
}

// DefaultParams are the starting values before tuning.
func DefaultParams() Params {
	// DurCap 40 and Overbid 0 from the paired A/B experiments in results/experiments.md (E5, E6b)
	return Params{BufferTicks: 1, DurCap: 40, MinDur: 3, ReserveFrac: 0.1, Overbid: 0, CancelEarly: true, MinCap: 2,
		GapOverbid:  0.2,                // round-2 Task 5: +17%/+14% on the spread map, inactive without a 20% drill price gap
		EmptyCancel: true,               // live game 15: an order queued at tick 0 left a store empty; never worse in A/B
		KeepSlot:    true, RenewBump: 2} // v4 simulator: renew in place at the cheap drill
}

// Policy keeps per-drill experience between ticks.
type Policy struct {
	P    Params
	bump map[int]int64 // extra offer per drill after being queued there
}

// New returns a supply policy.
func New(p Params) *Policy { return &Policy{P: p, bump: map[int]int64{}} }

// Plan is the supply decision for one tick.
type Plan struct {
	Actions   []agent.Action
	StockNext map[int]int     // units on the shelf at the next shopping step, per store
	UnitCost  map[int]float64 // replacement cost per delivered unit, per store
}

// lastDelivery is the last tick a contract will deliver, given the cancel-early rule.
func (s *Policy) lastDelivery(c twin.Contract, T int) int {
	if c.End > T {
		return T
	}
	if s.P.CancelEarly && c.End-1 >= c.Start+1 {
		return c.End - 1
	}
	return c.End
}

func delivers(c twin.Contract, tick, last int) bool {
	return c.Status == twin.Active && tick >= c.Start+1 && tick <= last
}

// ClearingPrice is the list price of the drill that supplies the last unit of aggregate demand.
func ClearingPrice(sup []agent.SupplierInfo, demand float64) int64 {
	if len(sup) == 0 {
		return 0
	}
	order := append([]agent.SupplierInfo(nil), sup...)
	sort.SliceStable(order, func(a, b int) bool { return order[a].Price < order[b].Price })
	cum := 0.0
	for _, d := range order {
		cum += float64(d.Cap)
		if cum >= demand {
			return d.Price
		}
	}
	return order[len(order)-1].Price
}

// MarketDemand estimates total units per tick the whole map will buy at static prices.
func MarketDemand(v agent.WorldView, unitCost float64) float64 {
	R := v.R()
	total := 0.0
	for _, st := range v.Stores {
		if st.Owner < 0 {
			continue
		}
		_, sold := agent.BestStaticPrice(agent.Pools(v, st.ID), R, unitCost, st.Shelf)
		total += float64(sold)
	}
	return total
}

// FirstContractCost is the cash needed for a store's first contract.
func FirstContractCost(expectedSales float64, offer int64, dur int) int64 {
	return int64(math.Ceil(expectedSales*2)) * offer * int64(dur)
}

// duration picks the contract length at the current tick, or 0 when nothing can deliver.
func (s *Policy) duration(v agent.TickView) (d int, deliveries int) {
	T := v.P.PlayingTicks
	maxD := twin.MaxDuration(v.P)
	if maxD < s.P.MinCap {
		return 0, 0
	}
	if s.P.DurCap > 0 && s.P.DurCap < maxD {
		maxD = s.P.DurCap
	}
	left := T - v.Tick - 1 // deliveries possible before the game ends
	if left < 1 || maxD < 2 {
		return 0, 0
	}
	d = maxD
	if end := T + 1 - v.Tick; end <= twin.MaxDuration(v.P) && end <= maxD+2 {
		// last contract: overrun the final tick by one so it is valued by the refund formula
		return end, left
	}
	if v.Tick+d == T && d > 3 {
		d-- // never end exactly on the final tick
	}
	n := d - 1
	if s.P.CancelEarly && d >= 3 {
		n = d - 2
	}
	if n > left {
		n = left
	}
	return d, n
}

// Plan decides cancels and new contracts for all our stores.
// sales is the expected units sold per tick for each store at its planned price.
func (s *Policy) Plan(v agent.TickView, sales map[int]float64) Plan {
	T := v.P.PlayingTicks
	out := Plan{StockNext: map[int]int{}, UnitCost: map[int]float64{}}
	free := make([]int, len(v.Suppliers))
	for i, d := range v.Suppliers {
		free[i] = d.Cap - d.Used
	}
	credit := make([]int, len(v.Suppliers)) // capacity our own expiring/cancelled contracts release
	minList := v.MinListPrice()
	pm := ClearingPrice(v.Suppliers, MarketDemand(v.WorldView, float64(minList)*1.1))
	cash := v.Teams[v.Me].Cash
	next := v.Tick + 1
	totalS := 0.0
	for _, own := range v.Mine {
		totalS += math.Max(0, sales[own.ID])
	}
	cash0 := float64(cash)

	for _, own := range v.Mine {
		S := sales[own.ID]
		shelf := v.Stores[own.ID].Shelf
		var mine []twin.Contract
		for _, c := range v.Contracts {
			if c.Store == own.ID {
				mine = append(mine, c)
			}
		}
		cancelled := map[int]bool{}
		release := func(c twin.Contract) {
			if s.P.KeepSlot && c.Status == twin.Active {
				credit[c.Supplier] += c.Qty
			}
		}
		// stuck QUEUED contracts: wait a little on long contracts, cancel otherwise
		for _, c := range mine {
			if c.Status != twin.Queued {
				continue
			}
			s.bump[c.Supplier]++
			age := v.Tick - c.Submitted
			starving := s.P.EmptyCancel && own.Stock == 0 && age >= 1
			if starving || float64(age) >= math.Max(1, 0.2*float64(c.Dur)) || c.End-next < 3 {
				out.Actions = append(out.Actions, agent.Action{Kind: agent.Cancel, ContractID: c.ID})
				cancelled[c.ID] = true
				cash += twin.Refund(c, v.Tick, v.P.CancelPenaltyPct)
			}
		}
		inflow := func(tick int) int {
			n := 0
			for _, c := range mine {
				if !cancelled[c.ID] && delivers(c, tick, s.lastDelivery(c, T)) {
					n += c.Qty
				}
			}
			return n
		}
		// cancel one tick before expiry when the delivery is not needed
		if s.P.CancelEarly {
			for _, c := range mine {
				// only after it has delivered: a 2-tick contract's single delivery is at End, and
				// cancelling it one tick before would refund 80% for nothing delivered
				if c.Status != twin.Active || c.End != next || c.End > T || c.Start+1 > v.Tick {
					continue
				}
				other := 0
				for _, o := range mine {
					if o.ID != c.ID && !cancelled[o.ID] && delivers(o, next, s.lastDelivery(o, T)) {
						other += o.Qty
					}
				}
				// A delivery is only worth taking for units that fit on the shelf and sell: anything
				// beyond the shelf is destroyed. The new orders were sized assuming this cancel, so
				// keeping the contract when sales exceed the shelf double-delivers into a full shelf.
				need := math.Min(S, float64(shelf))
				if next > T {
					need = 0
				}
				gap := need - float64(own.Stock+other) // units this delivery would usefully add
				if gap < 0.5*float64(c.Qty) || next >= T {
					// on the final tick an undelivered unit is worth 1.6x its cost as a refund
					// but only the cheapest list price on the shelf, so cancel unless it sells
					if next >= T && gap > 0 {
						continue
					}
					out.Actions = append(out.Actions, agent.Action{Kind: agent.Cancel, ContractID: c.ID})
					cancelled[c.ID] = true
					cash += twin.Refund(c, v.Tick, v.P.CancelPenaltyPct)
					release(c)
				}
			}
		}
		// contracts expiring at the next step free their capacity for a renewal queued now
		for _, c := range mine {
			if !cancelled[c.ID] && c.Status == twin.Active && c.End == next && c.End <= T {
				release(c)
			}
		}
		// projected shelf at the next shopping step and after it
		in1 := inflow(next)
		stock1 := own.Stock + in1
		if stock1 > shelf {
			stock1 = shelf
		}
		out.StockNext[own.ID] = stock1
		// replacement cost for pricing
		cost, qty := 0.0, 0
		for _, c := range mine {
			if c.Status == twin.Active && !cancelled[c.ID] {
				cost += float64(c.Offer) * float64(c.Qty) * twin.CostPerDelivered(c.Dur, s.P.CancelEarly)
				qty += c.Qty
			}
		}
		d, n := s.duration(v)
		dd := d
		if dd < 3 {
			dd = 3
		}
		out.UnitCost[own.ID] = float64(minList) * twin.CostPerDelivered(dd, s.P.CancelEarly)
		if qty > 0 {
			out.UnitCost[own.ID] = cost / float64(qty)
		}
		if d == 0 || S <= 0 {
			continue
		}
		after1 := float64(stock1) - math.Min(S, float64(stock1))
		in2 := float64(inflow(next + 1))
		rate := S - in2
		buffer := s.P.BufferTicks*S - after1
		willStockOut := after1+in2 < S
		if !(rate > 0.15*S || willStockOut) {
			continue
		}
		q := rate + buffer/float64(n)
		if willStockOut && q < S-after1-in2 {
			q = S - after1 - in2
		}
		room := float64(shelf) - after1 - in2
		if q > room {
			q = room
		}
		want := int(math.Ceil(q))
		if want < 1 {
			continue
		}
		// affordability: shorten first, then shrink
		budget := float64(cash) * (1 - s.P.ReserveFrac)
		if s.P.ShareBudget && totalS > 0 {
			// this store's share of the plan's cash, so one store's long contract cannot starve the other
			budget = math.Min(budget, cash0*(1-s.P.ReserveFrac)*S/totalS)
		}
		order := make([]int, len(v.Suppliers))
		for i := range order {
			order[i] = i
		}
		offer := func(i int) int64 {
			o := v.Suppliers[i].Price + s.bump[i]
			contested := v.Tick == 0 || free[i] < want || s.bump[i] > 0
			if contested && pm > v.Suppliers[i].Price {
				o += int64(math.Floor(s.P.Overbid*float64(pm-v.Suppliers[i].Price) + 0.5))
			}
			if contested && s.P.GapOverbid > 0 {
				// the next-cheapest drill that could take the order: worth paying part of the gap
				// to keep the cheap one, never as much as switching would cost
				next := int64(math.MaxInt64)
				for j, d := range v.Suppliers {
					if j != i && d.Price >= v.Suppliers[i].Price && d.Cap-d.Used >= want && d.Price < next {
						next = d.Price
					}
				}
				if next != math.MaxInt64 && float64(next) >= 1.2*float64(v.Suppliers[i].Price) {
					g := v.Suppliers[i].Price + int64(s.P.GapOverbid*float64(next-v.Suppliers[i].Price))
					if g > next-1 {
						g = next - 1
					}
					if g > o {
						o = g
					}
				}
			}
			return o
		}
		sort.SliceStable(order, func(a, b int) bool { return offer(order[a]) < offer(order[b]) })
		for _, i := range order {
			if want <= 0 {
				break
			}
			take := want
			if avail := free[i] + credit[i]; avail < take {
				take = avail
			}
			if take < 1 {
				continue
			}
			o := offer(i)
			if take > free[i] && s.P.RenewBump > 0 {
				o += s.P.RenewBump // relies on capacity we release: beat rivals queued at list
			}
			dur := d
			for dur > s.P.MinDur && float64(o)*float64(take)*float64(dur) > budget {
				dur--
			}
			if c := float64(o) * float64(dur); float64(take)*c > budget {
				take = int(budget / c)
			}
			if take < 1 || dur < 2 {
				continue
			}
			out.Actions = append(out.Actions, agent.Action{Kind: agent.Submit, Store: own.ID, Supplier: i, Qty: take, Price: o, Dur: dur})
			spent := o * int64(take) * int64(dur)
			cash -= spent
			budget -= float64(spent)
			fromFree := take
			if fromFree > free[i] {
				fromFree = free[i]
			}
			if fromFree < 0 {
				fromFree = 0
			}
			free[i] -= fromFree
			credit[i] -= take - fromFree
			want -= take
		}
	}
	return out
}
