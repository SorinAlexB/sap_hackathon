// Package zoo holds opponent agents for tournaments. Naive mirrors the reference playbot;
// Economist is the team's baseline from hackitall1.md. Other opponents are added by Task 9.
package zoo

import (
	"math"

	"spicerush/agent"
	"spicerush/twin"
)

// Naive copies playbot/internal/strategy/naive.go: bid 30% of cash on rounds until one bid
// is placed, one contract of 10 units on the first store (duration clamped to the cap),
// price 1.2 x the supplier's list price.
type Naive struct {
	bid    bool
	signed bool
	priced map[int]bool
}

func NewNaive() *Naive                   { return &Naive{priced: map[int]bool{}} }
func (n *Naive) Name() string            { return "naive" }
func (n *Naive) OnLobby(agent.WorldView) {}
func (n *Naive) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	if n.bid || len(v.Open) == 0 || v.Open[0].Leader == v.Me {
		return nil, nil
	}
	r := v.Open[0]
	amt := int64(float64(v.Teams[v.Me].Cash) * 0.3)
	if amt <= r.HighBid {
		amt = r.HighBid + 1
	}
	n.bid = true
	return []agent.Bid{{RoundID: r.ID, Amount: amt}}, nil
}
func (n *Naive) OnTick(v agent.TickView) []agent.Action {
	if len(v.Mine) == 0 {
		return nil
	}
	var out []agent.Action
	s := v.Mine[0].ID
	live := 0
	for _, c := range v.Contracts {
		if c.Store == s {
			live++
		}
	}
	if live == 0 && !n.signed || live == 0 && v.Tick%5 == 0 {
		sup := v.Suppliers[0]
		out = append(out, agent.Action{Kind: agent.Submit, Store: s, Supplier: sup.ID, Qty: 10, Price: sup.Price, Dur: twin.MaxDuration(v.P)})
		n.signed = true
		if !n.priced[s] {
			n.priced[s] = true
			out = append(out, agent.Action{Kind: agent.SetPrice, Store: s, Price: int64(float64(sup.Price) * 1.2)})
		}
	}
	return out
}

// Economist bids up to 0.4 x estimated store profit with smallest raises, falls back to
// bidding hard when stores run out, prices at (R+c)/2 and restocks recent sales + buffer.
type Economist struct {
	Frac  float64
	last  map[int]int // store -> stock last tick
	tries int
	round int
}

func NewEconomist() *Economist               { return &Economist{Frac: 0.4, last: map[int]int{}, round: -1} }
func (e *Economist) Name() string            { return "economist" }
func (e *Economist) OnLobby(agent.WorldView) {}

func storeValue(v agent.WorldView, s int) float64 {
	R := v.R()
	c := float64(v.MinListPrice()) * 1.25
	teams := len(v.Teams)
	share := math.Min(1, float64(teams*v.P.MaxStoresPerTeam)/float64(len(v.Stores)))
	cust := 0.0
	for _, zi := range v.Stores[s].Zones {
		n := float64(len(v.Zones[zi].Stores)) * share
		cust += float64(v.Zones[zi].Pop) / math.Max(1, n)
	}
	return v.P.DPC * cust * (R - c) * (R - c) / (4 * R) * float64(v.P.PlayingTicks)
}

func (e *Economist) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	var acts []agent.Action
	if len(v.Open) == 0 {
		return nil, acts
	}
	r := v.Open[0]
	me := v.Teams[v.Me]
	if r.ID != e.round {
		e.round, e.tries = r.ID, 0
	}
	if me.Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me || e.tries > 3 {
		return nil, acts
	}
	val := storeValue(v.WorldView, r.Store)
	ceil := e.Frac * val
	if me.Stores == 0 && len(v.Remaining) < 4 {
		ceil = math.Max(ceil, 0.6*float64(me.Cash))
	}
	ceil = math.Min(ceil, 0.7*float64(me.Cash))
	amt := r.HighBid + 1 + r.HighBid/20
	if amt < v.P.MinBid {
		amt = v.P.MinBid
	}
	if float64(amt) > ceil {
		return nil, acts
	}
	e.tries++
	return []agent.Bid{{RoundID: r.ID, Amount: amt}}, acts
}

func (e *Economist) OnTick(v agent.TickView) []agent.Action {
	var out []agent.Action
	R := v.R()
	c := float64(v.MinListPrice()) * 1.25
	price := agent.StaticPrice(R, c)
	dur := twin.MaxDuration(v.P)
	for _, m := range v.Mine {
		if m.Price != price && m.Stock > 0 || m.Price == 0 {
			p := price
			if m.Stock == 0 && v.Tick < 2 {
				p = agent.ParkPrice(R)
			}
			out = append(out, agent.Action{Kind: agent.SetPrice, Store: m.ID, Price: p})
		}
		live := 0
		for _, ct := range v.Contracts {
			if ct.Store == m.ID && ct.End > v.Tick+1 {
				live += ct.Qty
			}
		}
		pools := agent.Pools(v.WorldView, m.ID)
		want, _ := twin.StoreSales(pools, price, R, 1<<30)
		need := int(float64(want)*1.1) - live
		if need > 0 && dur >= 2 && v.Tick+2 <= v.P.PlayingTicks {
			for _, s := range v.Suppliers {
				if s.Cap-s.Used >= need {
					out = append(out, agent.Action{Kind: agent.Submit, Store: m.ID, Supplier: s.ID, Qty: need, Price: s.Price, Dur: dur})
					break
				}
			}
		}
	}
	return out
}
