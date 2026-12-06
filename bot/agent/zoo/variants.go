package zoo

import (
	"math"
	"math/rand"
	"sort"

	"spicerush/agent"
	"spicerush/twin"
)

// jit perturbs x by up to +-frac so tournaments do not overfit one fixed rival.
func jit(rng *rand.Rand, x, frac float64) float64 { return x * (1 + (rng.Float64()*2-1)*frac) }

// restock signs one contract per chosen drill for the part of a store's expected sales not
// already covered. buffer scales the target, fill caps it by shelf share, bump raises the
// offer above list, nsup splits the order over that many cheapest drills.
func restock(v agent.TickView, m agent.OwnStore, price int64, buffer, fill float64, bump int64, nsup int) []agent.Action {
	dur := twin.MaxDuration(v.P)
	if dur < 2 || v.Tick+2 > v.P.PlayingTicks {
		return nil
	}
	R := v.R()
	want, _ := twin.StoreSales(agent.Pools(v.WorldView, m.ID), price, R, 1<<30)
	live := 0
	for _, c := range v.Contracts {
		if c.Store == m.ID && c.End > v.Tick+1 {
			live += c.Qty
		}
	}
	// cancel contracts stuck in the queue: a queued contract that expires refunds nothing
	// (real teams do not let that happen; without this every simple persona went bankrupt
	// in the local 20-team game)
	var out []agent.Action
	for _, c := range v.Contracts {
		if c.Store == m.ID && c.Status == twin.Queued && v.Tick-c.Submitted >= 3 {
			out = append(out, agent.Action{Kind: agent.Cancel, ContractID: c.ID})
			live -= c.Qty
		}
	}
	need := int(float64(want)*buffer) - live
	if limit := int(fill*float64(v.Stores[m.ID].Shelf)) - live; need > limit {
		need = limit
	}
	if need <= 0 {
		return out
	}
	order := make([]int, len(v.Suppliers))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return v.Suppliers[order[a]].Price < v.Suppliers[order[b]].Price })
	var chosen []int
	for _, i := range order {
		if len(chosen) == nsup {
			break
		}
		if v.Suppliers[i].Cap-v.Suppliers[i].Used <= 0 {
			continue // full: the order would only sit in the queue
		}
		chosen = append(chosen, i)
	}
	if len(chosen) == 0 {
		return out
	}
	share := (need + len(chosen) - 1) / len(chosen)
	perTick := 0.0
	qty := make([]int, len(chosen))
	for k, i := range chosen {
		q := share
		if free := v.Suppliers[i].Cap - v.Suppliers[i].Used; q > free {
			q = free
		}
		if q < 0 {
			q = 0
		}
		qty[k] = q
		perTick += float64(q) * float64(v.Suppliers[i].Price+bump)
	}
	// the full cost is charged up front: shorten the contract, then shrink it, to fit the cash
	budget := 0.9 * float64(v.Teams[v.Me].Cash)
	if perTick <= 0 {
		return out
	}
	// shorten at most to 12 ticks (or the game's cap): a 2-tick contract pays two ticks for one
	// delivery, and short contracts on low cash spiral into bankruptcy; shrink the quantity instead
	minDur := 12
	if minDur > dur {
		minDur = dur
	}
	for dur > minDur && perTick*float64(dur) > budget {
		dur--
	}
	scale := 1.0
	if perTick*float64(dur) > budget {
		scale = budget / (perTick * float64(dur))
	}
	for k, i := range chosen {
		q := int(float64(qty[k]) * scale)
		if q < 1 {
			continue
		}
		out = append(out, agent.Action{Kind: agent.Submit, Store: m.ID, Supplier: i, Qty: q, Price: v.Suppliers[i].Price + bump, Dur: dur})
	}
	return out
}

// econTick is the Economist's pricing and restocking with a cash-aware contract length.
func econTick(v agent.TickView) []agent.Action {
	var out []agent.Action
	R := v.R()
	price := agent.StaticPrice(R, float64(v.MinListPrice())*1.25)
	for _, m := range v.Mine {
		p := price
		if m.Stock == 0 && v.Tick < 2 {
			p = agent.ParkPrice(R)
		}
		out = append(out, setPrice(m, p)...)
		out = append(out, restock(v, m, price, 1.1, 1, 0, 1)...)
	}
	return out
}

func setPrice(m agent.OwnStore, p int64) []agent.Action {
	if m.Price == p {
		return nil
	}
	return []agent.Action{{Kind: agent.SetPrice, Store: m.ID, Price: p}}
}

// base gives opponents the lobby and tick plumbing; embedding types override what differs.
type base struct{ name string }

func (b base) Name() string            { return b.name }
func (b base) OnLobby(agent.WorldView) {}

// --- Baseline: 5% of cash on the first two stores, 40 units per tick at list price, fixed (R+c)/2 ---

type Baseline struct {
	base
	bids  int
	round int
	frac  float64
}

func NewBaseline(seed int64) *Baseline {
	rng := rand.New(rand.NewSource(seed))
	return &Baseline{base: base{"baseline"}, round: -1, frac: jit(rng, 0.05, 0.15)}
}

func (b *Baseline) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	if len(v.Open) == 0 || b.bids >= v.P.MaxStoresPerTeam || v.Open[0].Leader == v.Me || v.Open[0].ID == b.round {
		return nil, nil
	}
	r := v.Open[0]
	amt := int64(b.frac * float64(v.Teams[v.Me].Cash))
	if amt <= r.HighBid {
		amt = r.HighBid + 1
	}
	b.round = r.ID
	b.bids++
	return []agent.Bid{{RoundID: r.ID, Amount: amt}}, nil
}

func (b *Baseline) OnTick(v agent.TickView) []agent.Action {
	var out []agent.Action
	price := agent.StaticPrice(v.R(), float64(v.MinListPrice())*1.25)
	cheapest := 0
	for i, s := range v.Suppliers {
		if s.Price < v.Suppliers[cheapest].Price {
			cheapest = i
		}
	}
	dur := twin.MaxDuration(v.P)
	for _, m := range v.Mine {
		out = append(out, setPrice(m, price)...)
		live := 0
		for _, c := range v.Contracts {
			if c.Store == m.ID {
				live += c.Qty
			}
		}
		if live == 0 && dur >= 2 && v.Tick+2 <= v.P.PlayingTicks {
			q := 40
			if free := v.Suppliers[cheapest].Cap - v.Suppliers[cheapest].Used; q > free {
				q = free
			}
			if q > 0 {
				out = append(out, agent.Action{Kind: agent.Submit, Store: m.ID, Supplier: cheapest, Qty: q, Price: v.Suppliers[cheapest].Price, Dur: dur})
			}
		}
	}
	return out
}

// --- Sniper: Economist logic, but one bid about 1.5 s before the deadline, preferring late rounds ---

type Sniper struct {
	*Economist
	round   int
	shot    bool
	snipeMs int
}

func NewSniper(seed int64) *Sniper {
	rng := rand.New(rand.NewSource(seed))
	e := NewEconomist()
	e.Frac = jit(rng, 0.4, 0.15)
	return &Sniper{Economist: e, round: -1, snipeMs: int(jit(rng, 1500, 0.15))}
}
func (s *Sniper) Name() string                           { return "sniper" }
func (s *Sniper) OnTick(v agent.TickView) []agent.Action { return econTick(v) }
func (s *Sniper) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	if len(v.Open) == 0 {
		return nil, nil
	}
	r := v.Open[0]
	if r.ID != s.round {
		s.round, s.shot = r.ID, false
	}
	me := v.Teams[v.Me]
	if s.shot || me.Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me {
		return nil, nil
	}
	window := s.snipeMs
	if w := v.P.RoundSeconds * 1000 * 3 / 10; window > w {
		window = w // short rounds: shoot at 30% of the round left
	}
	if r.MsLeft > window {
		return nil, nil
	}
	s.shot = true
	progress := 1 - float64(len(v.Remaining))/float64(len(v.Stores))
	ceil := s.Frac * (0.5 + 0.5*progress) * storeValue(v.WorldView, r.Store)
	if me.Stores == 0 && len(v.Remaining) < 4 {
		ceil = math.Max(ceil, 0.6*float64(me.Cash))
	}
	ceil = math.Min(ceil, 0.7*float64(me.Cash))
	amt := r.HighBid + 1 + r.HighBid/20
	if amt < v.P.MinBid {
		amt = v.P.MinBid
	}
	if float64(amt) > ceil {
		return nil, nil
	}
	return []agent.Bid{{RoundID: r.ID, Amount: amt}}, nil
}

// --- RatingBuilder: Economist auction, 12% under static price for the first 40% of the game, buffer for >=90% service ---

type RatingBuilder struct {
	*Economist
	disc float64
}

func NewRatingBuilder(seed int64) *RatingBuilder {
	rng := rand.New(rand.NewSource(seed))
	return &RatingBuilder{Economist: NewEconomist(), disc: jit(rng, 0.12, 0.2)}
}
func (r *RatingBuilder) Name() string { return "ratingbuilder" }
func (r *RatingBuilder) OnTick(v agent.TickView) []agent.Action {
	var out []agent.Action
	static := agent.StaticPrice(v.R(), float64(v.MinListPrice())*1.25)
	price := static
	if float64(v.Tick) < 0.4*float64(v.P.PlayingTicks) {
		price = int64(float64(static) * (1 - r.disc))
	}
	for _, m := range v.Mine {
		p := price
		if m.Stock == 0 && v.Tick < 2 {
			p = agent.ParkPrice(v.R())
		}
		out = append(out, setPrice(m, p)...)
		out = append(out, restock(v, m, price, 1.3, 1, 0, 1)...)
	}
	return out
}

// --- SupplyHog: bids up to 0.6 x value (favouring big shelves), list+2, two drills, shelves ~70% full, 10% under (R+c)/2 ---

type SupplyHog struct {
	*Economist
	bump int64
}

func NewSupplyHog(seed int64) *SupplyHog {
	rng := rand.New(rand.NewSource(seed))
	e := NewEconomist()
	e.Frac = jit(rng, 0.6, 0.15)
	return &SupplyHog{Economist: e, bump: int64(2 + rng.Intn(2))}
}
func (s *SupplyHog) Name() string { return "supplyhog" }
func (s *SupplyHog) OnTick(v agent.TickView) []agent.Action {
	var out []agent.Action
	price := int64(0.9 * float64(agent.StaticPrice(v.R(), float64(v.MinListPrice())*1.25)))
	for _, m := range v.Mine {
		p := price
		if m.Stock == 0 && v.Tick < 2 {
			p = agent.ParkPrice(v.R())
		}
		out = append(out, setPrice(m, p)...)
		out = append(out, restock(v, m, price, 1.2, 0.7, s.bump, 2)...)
	}
	return out
}

// --- Maniac: bids a large share of its cash on every store until it owns two ---

type Maniac struct {
	*Economist
	frac  float64
	round int
}

func NewManiac(seed int64) *Maniac {
	rng := rand.New(rand.NewSource(seed))
	return &Maniac{Economist: NewEconomist(), frac: jit(rng, 0.45, 0.15), round: -1}
}
func (m *Maniac) Name() string                           { return "maniac" }
func (m *Maniac) OnTick(v agent.TickView) []agent.Action { return econTick(v) }
func (m *Maniac) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	if len(v.Open) == 0 {
		return nil, nil
	}
	r := v.Open[0]
	if r.ID == m.round || v.Teams[v.Me].Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me {
		return nil, nil
	}
	amt := int64(m.frac * float64(v.Teams[v.Me].Cash))
	if amt <= r.HighBid {
		amt = r.HighBid + 1
	}
	if amt > v.Teams[v.Me].Cash {
		return nil, nil
	}
	m.round = r.ID
	return []agent.Bid{{RoundID: r.ID, Amount: amt}}, nil
}

// --- Dumper: Economist, but prices at cost to take the customers ---

type Dumper struct{ *Economist }

func NewDumper() *Dumper       { return &Dumper{NewEconomist()} }
func (d *Dumper) Name() string { return "dumper" }
func (d *Dumper) OnTick(v agent.TickView) []agent.Action {
	var out []agent.Action
	price := int64(math.Ceil(float64(v.MinListPrice()) * 1.25 * 1.02))
	for _, m := range v.Mine {
		p := price
		if m.Stock == 0 && v.Tick < 2 {
			p = agent.ParkPrice(v.R())
		}
		out = append(out, setPrice(m, p)...)
		out = append(out, restock(v, m, price, 1.1, 1, 0, 1)...)
	}
	return out
}

// --- Cheapskate: minimum bids on late stores, small contracts, Economist pricing ---

type Cheapskate struct {
	*Economist
	round int
}

func NewCheapskate() *Cheapskate   { return &Cheapskate{Economist: NewEconomist(), round: -1} }
func (c *Cheapskate) Name() string { return "cheapskate" }
func (c *Cheapskate) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	if len(v.Open) == 0 {
		return nil, nil
	}
	r := v.Open[0]
	if r.ID == c.round || v.Teams[v.Me].Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me || r.HighBid > 0 {
		return nil, nil
	}
	if float64(len(v.Remaining)) > 0.4*float64(len(v.Stores)) || r.MsLeft > 600 {
		return nil, nil
	}
	c.round = r.ID
	return []agent.Bid{{RoundID: r.ID, Amount: v.P.MinBid}}, nil
}
func (c *Cheapskate) OnTick(v agent.TickView) []agent.Action {
	var out []agent.Action
	price := agent.StaticPrice(v.R(), float64(v.MinListPrice())*1.25)
	for _, m := range v.Mine {
		p := price
		if m.Stock == 0 && v.Tick < 2 {
			p = agent.ParkPrice(v.R())
		}
		out = append(out, setPrice(m, p)...)
		out = append(out, restock(v, m, price, 0.6, 1, 0, 1)...)
	}
	return out
}

// --- TierUrgency: the team's strategy-PDF policy (section 6) ---
// V = sum over a store's zones of pop/n(z); Gross = m x V x T; ceiling f0 + (fmax-f0) u of Gross while
// we own nothing, f0 x Gross for the second store (skipped below the median V); one shot 1.5 s
// before the deadline (3 s when u is high).

type TierUrgency struct {
	*Economist
	f0, fmax float64
	round    int
	shot     bool
}

func NewTierUrgency(seed int64) *TierUrgency {
	rng := rand.New(rand.NewSource(seed))
	return &TierUrgency{Economist: NewEconomist(), f0: jit(rng, 0.4, 0.15), fmax: jit(rng, 0.9, 0.1), round: -1}
}
func (t *TierUrgency) Name() string                           { return "tierurgency" }
func (t *TierUrgency) OnTick(v agent.TickView) []agent.Action { return econTick(v) }

func effCustomers(v agent.WorldView, s int) float64 {
	share := math.Min(1, float64(len(v.Teams)*v.P.MaxStoresPerTeam)/float64(len(v.Stores)))
	cust := 0.0
	for _, zi := range v.Stores[s].Zones {
		n := math.Max(1, float64(len(v.Zones[zi].Stores))*share)
		cust += float64(v.Zones[zi].Pop) / n
	}
	return cust
}

func (t *TierUrgency) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	if len(v.Open) == 0 {
		return nil, nil
	}
	r := v.Open[0]
	if r.ID != t.round {
		t.round, t.shot = r.ID, false
	}
	me := v.Teams[v.Me]
	if t.shot || me.Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me {
		return nil, nil
	}
	R := v.R()
	c := float64(v.MinListPrice()) * 1.25
	m := v.P.DPC * (R - c) * (R - c) / (4 * R)
	gross := m * effCustomers(v.WorldView, r.Store) * float64(v.P.PlayingTicks-2)
	rivalsWithout := 0
	for i, tm := range v.Teams {
		if i != v.Me && tm.Stores == 0 {
			rivalsWithout++
		}
	}
	K := 3 + float64(rivalsWithout)/2
	u := math.Max(0, math.Min(1, 1-float64(len(v.Remaining)+1)/K))
	var ceil float64
	if me.Stores == 0 {
		ceil = gross * (t.f0 + (t.fmax-t.f0)*u)
	} else {
		var vals []float64
		for _, s := range v.Remaining {
			vals = append(vals, effCustomers(v.WorldView, s))
		}
		sort.Float64s(vals)
		if len(vals) > 0 && effCustomers(v.WorldView, r.Store) < vals[len(vals)/2] {
			return nil, nil
		}
		ceil = t.f0 * gross
	}
	ceil = math.Min(ceil, 0.8*float64(me.Cash))
	window := 1500
	if u > 0.5 {
		window = 3000
	}
	if w := v.P.RoundSeconds * 1000 * 3 / 10; window > w {
		window = w
	}
	if r.MsLeft > window {
		return nil, nil
	}
	t.shot = true
	amt := r.HighBid + 1 + r.HighBid/20
	if amt < v.P.MinBid {
		amt = v.P.MinBid
	}
	if float64(amt) > ceil {
		return nil, nil
	}
	return []agent.Bid{{RoundID: r.ID, Amount: amt}}, nil
}

// --- LateSniper: commits to its own price in the last ~100 ms, after everyone else ---
// The server broadcasts auction state every 250 ms, so a bid this late cannot react to bids placed
// shortly before it: the sniper bids blind at max(high bid + 1, its target), its target being a share of
// the store's value. In tournaments it gets the lowest latency, so its bid lands after ours.

type LateSniper struct {
	*Economist
	round   int
	shot    bool
	snipeMs int
	share   float64 // target price as a share of store value
	cashCap float64
}

func NewLateSniper(seed int64) *LateSniper {
	rng := rand.New(rand.NewSource(seed))
	return &LateSniper{Economist: NewEconomist(), round: -1, snipeMs: 60 + rng.Intn(100), share: jit(rng, 0.25, 0.4), cashCap: 0.9}
}
func (l *LateSniper) Name() string                           { return "latesniper" }
func (l *LateSniper) OnTick(v agent.TickView) []agent.Action { return econTick(v) }
func (l *LateSniper) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	if len(v.Open) == 0 {
		return nil, nil
	}
	r := v.Open[0]
	if r.ID != l.round {
		l.round, l.shot = r.ID, false
	}
	me := v.Teams[v.Me]
	if l.shot || me.Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me || r.MsLeft > l.snipeMs {
		return nil, nil
	}
	l.shot = true
	// keep ~11k for stock, like the real late snipers (pi, Erikobot-1, Stefan 3 kept 8-15k):
	// spending 90% of what is left on the second store left nothing to buy spice with
	limit := math.Min(0.6*storeValue(v.WorldView, r.Store), math.Min(l.cashCap*float64(me.Cash), float64(me.Cash)-0.11*float64(v.P.StartingBalance)))
	amt := int64(math.Min(l.share*storeValue(v.WorldView, r.Store), limit*l.share/0.6))
	if amt <= r.HighBid {
		amt = r.HighBid + 1
	}
	if float64(amt) > limit {
		return nil, nil
	}
	return []agent.Bid{{RoundID: r.ID, Amount: amt}}, nil
}

// Names lists every opponent ByName accepts.
func Names() []string {
	return []string{"naive", "baseline", "economist", "sniper", "ratingbuilder", "supplyhog", "maniac", "dumper", "cheapskate", "tierurgency", "latesniper", "leader", "midpack", "midlow", "grabber"}
}

// ByName builds an opponent; seed jitters its numeric parameters.
func ByName(name string, seed int64) (agent.Agent, bool) {
	switch name {
	case "naive":
		return NewNaive(), true
	case "baseline":
		return NewBaseline(seed), true
	case "economist":
		e := NewEconomist()
		e.Frac = jit(rand.New(rand.NewSource(seed)), 0.4, 0.15)
		return e, true
	case "sniper":
		return NewSniper(seed), true
	case "ratingbuilder":
		return NewRatingBuilder(seed), true
	case "supplyhog":
		return NewSupplyHog(seed), true
	case "maniac":
		return NewManiac(seed), true
	case "dumper":
		return NewDumper(), true
	case "cheapskate":
		return NewCheapskate(), true
	case "tierurgency":
		return NewTierUrgency(seed), true
	case "latesniper":
		return NewLateSniper(seed), true
	case "leader":
		return NewLeader(seed), true
	case "midpack":
		return NewMidpack(seed), true
	case "midlow":
		return NewMidpackLow(seed), true
	case "grabber":
		return NewGrabber(seed), true
	}
	return nil, false
}
