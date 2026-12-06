package zoo

import (
	"math"
	"math/rand"
	"sort"

	"spicerush/agent"
	"spicerush/twin"
)

// Opponents modelled on the recorded practice games (games 12 and 13, 20 teams, 500 ticks).
//
// Leader copies the houses that won those games: one late shot of nearly all its cash on a store
// in the top of the remaining value distribution, a cheap second store late in the auction, a price
// path that invests in rating mid-game and harvests at the end (≈0.43·R until tick 200, then rising
// to ≈0.64·R), scarcity pricing while stock is short, and rolling max-length list-price contracts.
//
// Midpack copies the middle of the table: a less committed auction and a flat price ≈0.52·R.

// effPop is a store's expected customers if every store in its zones is owned.
func effPop(v agent.WorldView, s int) float64 {
	c := 0.0
	for _, z := range v.Stores[s].Zones {
		c += float64(v.Zones[z].Pop) / math.Max(1, float64(len(v.Zones[z].Stores)))
	}
	return c
}

type Leader struct {
	name      string
	keep      float64 // cash kept after the big bid
	pct       float64 // value percentile a first store must reach
	snipeMs   int
	lo, hi    float64 // price as a share of R: invest level, final level
	investEnd float64 // share of the game spent investing
	flat      bool    // Midpack: flat price at lo
	firstFrac float64 // Midpack: share of cash for the first store
	grabCap   float64 // Grabber: most it pays for any store (0 = not a grabber)
	round     int
	shot      bool
	bump      map[int]int64
	rng       *rand.Rand
}

func NewLeader(seed int64) *Leader {
	rng := rand.New(rand.NewSource(seed))
	return &Leader{name: "leader", keep: jit(rng, 11000, 0.2), pct: jit(rng, 0.7, 0.1), snipeMs: 150 + rng.Intn(300),
		lo: jit(rng, 0.43, 0.04), hi: jit(rng, 0.64, 0.03), investEnd: jit(rng, 0.4, 0.15), round: -1, bump: map[int]int64{}, rng: rng}
}

func NewMidpack(seed int64) *Leader {
	rng := rand.New(rand.NewSource(seed))
	return &Leader{name: "midpack", keep: jit(rng, 15000, 0.3), pct: jit(rng, 0.5, 0.2), snipeMs: 300 + rng.Intn(1200),
		lo: jit(rng, 0.53, 0.04), flat: true, firstFrac: jit(rng, 0.8, 0.1), round: -1, bump: map[int]int64{}, rng: rng}
}

// NewMidpackLow prices like the field in live game 20 (zone averages 29-31, about 0.47 R).
func NewMidpackLow(seed int64) *Leader {
	l := NewMidpack(seed)
	l.name = "midlow"
	l.lo = jit(rand.New(rand.NewSource(seed+7)), 0.47, 0.03)
	return l
}

// NewGrabber plays like the cheap-store teams of live game 20 (beta, kappa, lambda, Erikobot-2,
// Echipa 13/14, gamma): small bids only (a few hundred up to ~35k), then midlow pricing and supply.
func NewGrabber(seed int64) *Leader {
	l := NewMidpackLow(seed)
	l.name = "grabber"
	l.grabCap = jit(rand.New(rand.NewSource(seed+11)), 18000, 0.9)
	return l
}

func (l *Leader) Name() string            { return l.name }
func (l *Leader) OnLobby(agent.WorldView) {}

func (l *Leader) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	var acts []agent.Action
	if len(v.Open) == 0 {
		return nil, acts
	}
	r := v.Open[0]
	if r.ID != l.round {
		l.round, l.shot = r.ID, false
	}
	me := v.Teams[v.Me]
	if l.shot || me.Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me || r.MsLeft > l.snipeMs {
		return nil, acts
	}
	l.shot = true
	var amt int64
	if l.grabCap > 0 {
		cap := math.Min(l.grabCap, float64(me.Cash)-l.keep)
		if len(v.Remaining) < 4 && me.Stores == 0 {
			cap = float64(me.Cash) - l.keep // last chance to avoid DNQ
		}
		amt = int64(math.Max(float64(r.HighBid)*1.15+300, 300+float64(l.rng.Intn(5000))))
		if float64(amt) > cap {
			amt = int64(cap)
		}
	} else if me.Stores == 0 {
		vals := []float64{effPop(v.WorldView, r.Store)}
		for _, s := range v.Remaining {
			vals = append(vals, effPop(v.WorldView, s))
		}
		sort.Float64s(vals)
		cut := vals[int(l.pct*float64(len(vals)-1))]
		urgent := len(v.Remaining) < 6
		if effPop(v.WorldView, r.Store) < cut && !urgent {
			return nil, acts
		}
		cap := float64(me.Cash) - l.keep
		if l.flat {
			cap = math.Min(cap, l.firstFrac*float64(me.Cash))
		}
		amt = int64(cap)
	} else {
		cap := math.Min(float64(me.Cash)-2000, 0.7*float64(me.Cash))
		amt = int64(math.Max(float64(r.HighBid)*1.15+300, 500+float64(l.rng.Intn(4000))))
		if float64(amt) > cap {
			amt = int64(cap)
		}
	}
	if amt <= r.HighBid || amt < v.P.MinBid {
		return nil, acts
	}
	return []agent.Bid{{RoundID: r.ID, Amount: amt}}, acts
}

// target price as a share of R at this tick
func (l *Leader) share(v agent.TickView) float64 {
	if l.flat {
		return l.lo
	}
	if v.Teams[v.Me].Cash < 30000 && v.Tick < v.P.PlayingTicks/2 {
		return 0.55 // bootstrap: build cash before investing in rating
	}
	T := float64(v.P.PlayingTicks)
	t := float64(v.Tick)
	if t < l.investEnd*T {
		return l.lo
	}
	f := (t - l.investEnd*T) / ((1-l.investEnd)*T - 10)
	return l.lo + (l.hi-l.lo)*math.Min(1, f)
}

func (l *Leader) OnTick(v agent.TickView) []agent.Action {
	var out []agent.Action
	R := v.R()
	for _, m := range v.Mine {
		pools := agent.Pools(v.WorldView, m.ID)
		p := int64(math.Round(l.share(v) * R))
		want, _ := twin.StoreSales(pools, p, R, 1<<30)
		// stock at the next shopping step: shelf now plus active deliveries
		in := 0
		for _, c := range v.Contracts {
			if c.Store == m.ID && c.Status == twin.Active && c.End >= v.Tick+1 {
				in += c.Qty
			}
		}
		stock := m.Stock + in
		if stock > v.Stores[m.ID].Shelf {
			stock = v.Stores[m.ID].Shelf
		}
		if stock <= 0 {
			p = agent.ParkPrice(R)
		} else {
			for p < agent.ParkPrice(R) {
				if w, _ := twin.StoreSales(pools, p, R, stock); w <= stock {
					break
				}
				p++
			}
		}
		out = append(out, setPrice(m, p)...)
		out = append(out, l.restock(v, m, want)...)
	}
	return out
}

// restock keeps contracts covering want units per tick, max length, cheapest drill with room.
func (l *Leader) restock(v agent.TickView, m agent.OwnStore, want int) []agent.Action {
	var out []agent.Action
	maxD := twin.MaxDuration(v.P)
	if maxD < 3 || v.Tick+2 > v.P.PlayingTicks {
		return nil
	}
	live := 0
	for _, c := range v.Contracts {
		if c.Store != m.ID {
			continue
		}
		if c.Status == twin.Queued {
			l.bump[c.Supplier]++
			if v.Tick-c.Submitted >= 3 {
				out = append(out, agent.Action{Kind: agent.Cancel, ContractID: c.ID})
				continue
			}
		}
		if c.End > v.Tick+1 {
			live += c.Qty
		}
	}
	need := int(math.Ceil(float64(want)*1.05)) - live
	if room := v.Stores[m.ID].Shelf/2 - live; need > room {
		need = room
	}
	if need < 1 {
		return out
	}
	order := make([]int, len(v.Suppliers))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return v.Suppliers[order[a]].Price < v.Suppliers[order[b]].Price })
	budget := 0.9 * float64(v.Teams[v.Me].Cash)
	for _, i := range order {
		if need < 1 {
			break
		}
		d := v.Suppliers[i]
		q := need
		if free := d.Cap - d.Used; q > free {
			q = free
		}
		if q < 1 {
			continue
		}
		offer := d.Price + int64(math.Min(2, float64(l.bump[i])))
		dur := maxD
		if left := v.P.PlayingTicks - v.Tick + 1; dur > left {
			dur = left
		}
		for dur > 12 && float64(offer)*float64(q)*float64(dur) > budget {
			dur--
		}
		if float64(offer)*float64(q)*float64(dur) > budget {
			q = int(budget / (float64(offer) * float64(dur)))
		}
		if q < 1 || dur < 2 {
			break
		}
		out = append(out, agent.Action{Kind: agent.Submit, Store: m.ID, Supplier: i, Qty: q, Price: offer, Dur: dur})
		budget -= float64(offer) * float64(q) * float64(dur)
		need -= q
	}
	return out
}
