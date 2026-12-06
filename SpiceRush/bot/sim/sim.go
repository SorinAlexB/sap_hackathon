// Package sim plays whole games (sequential auction + PLAYING) in-process on the twin world,
// so strategy changes can be A/B tested in seconds instead of one live 15-minute game each.
//
// Auction model: rounds of RoundMs split into SliceMs time slices. The server broadcasts the
// round state every PollMs, so agents see a high bid that can be up to PollMs stale; a bid lands
// LatencyMs (per team) after it is sent and is rejected if it lands after the deadline, is not
// above the live high bid, is unaffordable, or the team leads or has no free store slot.
// Every admitted attempt starts the team's bid cooldown.
package sim

import (
	"encoding/json"
	"math/rand"
	"os"
	"sort"

	"spicerush/agent"
	"spicerush/twin"
)

// MapFile is the map format of tools/mapgen.py (and sim/maps/*.json).
type MapFile struct {
	Name   string `json:"name"`
	Stores []struct {
		Name          string `json:"name"`
		ShelfCapacity int    `json:"shelfCapacity"`
	} `json:"stores"`
	Zones []struct {
		Name       string   `json:"name"`
		Population int      `json:"population"`
		Stores     []string `json:"stores"`
	} `json:"zones"`
	Suppliers []struct {
		Name            string `json:"name"`
		PricePerUnit    int64  `json:"pricePerUnit"`
		CapacityPerTick int    `json:"capacityPerTick"`
	} `json:"suppliers"`
}

// LoadMap reads a map JSON file.
func LoadMap(path string) (MapFile, error) {
	var m MapFile
	b, err := os.ReadFile(path)
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(b, &m)
}

// Config are the game settings of one simulated game.
type Config struct {
	P         twin.Params
	Seed      int64
	SliceMs   int // agent decision granularity (default 50)
	PollMs    int // server broadcast interval (default 250)
	SafeMs    int // what the agents are told is a safe send margin (default 250)
	LatencyMs []int
	Quiet     bool
}

// Result is the outcome of one game.
type Result struct {
	Names  []string
	Scores []int64
	Paid   []int64 // auction spend per team
	Stores [][]int // stores won per team
	Value  []int   // per team: sum of populations of the zones its stores serve
	Units  []int64 // units sold per team
	Rev    []int64 // revenue per team
	Lost   []int64 // delivered units discarded for lack of shelf space, per team
	World  *twin.World
}

type round struct {
	id      int
	store   int
	high    int64
	leader  int
	visHigh int64 // as last broadcast
	visLead int
}

// Run plays one game. agents[i] plays team i.
func Run(m MapFile, agents []agent.Agent, cfg Config) Result {
	if cfg.SliceMs <= 0 {
		cfg.SliceMs = 50
	}
	if cfg.PollMs <= 0 {
		cfg.PollMs = 250
	}
	if cfg.SafeMs <= 0 {
		cfg.SafeMs = 250
	}
	rng := rand.New(rand.NewSource(cfg.Seed))
	n := len(agents)
	lat := make([]int, n)
	for i := range lat {
		if i < len(cfg.LatencyMs) {
			lat[i] = cfg.LatencyMs[i]
		} else {
			lat[i] = 30 + rng.Intn(90)
		}
	}
	idx := map[string]int{}
	var stores []twin.Store
	for i, s := range m.Stores {
		idx[s.Name] = i
		stores = append(stores, twin.Store{ID: i, Name: s.Name, Shelf: s.ShelfCapacity, Owner: -1})
	}
	var zones []twin.Zone
	for i, z := range m.Zones {
		zz := twin.Zone{ID: i, Name: z.Name, Pop: z.Population}
		for _, sn := range z.Stores {
			if j, ok := idx[sn]; ok {
				zz.Stores = append(zz.Stores, j)
			}
		}
		sort.Ints(zz.Stores)
		zones = append(zones, zz)
	}
	var sups []twin.Supplier
	for i, s := range m.Suppliers {
		sups = append(sups, twin.Supplier{ID: i, Name: s.Name, Price: s.PricePerUnit, Cap: s.CapacityPerTick})
	}
	w := twin.NewWorld(cfg.P, stores, zones, sups, n)
	g := &game{w: w, agents: agents, cfg: cfg, rng: rng, lat: lat, paid: make([]int64, n), units: make([]int64, n), lost: make([]int64, n)}
	for i, a := range agents {
		a.OnLobby(g.worldView(i))
	}
	g.auction()
	g.play()
	res := Result{Paid: g.paid, Units: g.units, Rev: w.Revenue, Lost: g.lost, World: w}
	for i, a := range agents {
		res.Names = append(res.Names, a.Name())
		res.Scores = append(res.Scores, w.Score(i))
		var mine []int
		val := 0
		for s := range w.Stores {
			if w.Stores[s].Owner == i {
				mine = append(mine, s)
				for _, z := range w.Stores[s].Zones {
					val += w.Zones[z].Pop
				}
			}
		}
		res.Stores = append(res.Stores, mine)
		res.Value = append(res.Value, val)
	}
	return res
}

type game struct {
	w      *twin.World
	agents []agent.Agent
	cfg    Config
	rng    *rand.Rand
	lat    []int
	paid   []int64
	units  []int64
	lost   []int64
	closed []agent.ClosedRound
}

func (g *game) worldView(me int) agent.WorldView {
	w := g.w
	v := agent.WorldView{Me: me, P: w.P}
	v.Stores = make([]agent.StoreInfo, len(w.Stores))
	for i, s := range w.Stores {
		v.Stores[i] = agent.StoreInfo{ID: i, Name: s.Name, Shelf: s.Shelf, Zones: s.Zones, Owner: s.Owner, Rating: s.Rating}
	}
	v.Zones = make([]agent.ZoneInfo, len(w.Zones))
	for i, z := range w.Zones {
		v.Zones[i] = agent.ZoneInfo{ID: i, Pop: z.Pop, Stores: z.Stores}
	}
	v.Suppliers = make([]agent.SupplierInfo, len(w.Suppliers))
	for i, s := range w.Suppliers {
		v.Suppliers[i] = agent.SupplierInfo{ID: i, Price: s.Price, Cap: s.Cap, Used: s.Used}
	}
	v.Teams = make([]agent.TeamInfo, len(g.agents))
	for i := range g.agents {
		v.Teams[i] = agent.TeamInfo{Cash: w.Cash[i], Revenue: w.Revenue[i]}
	}
	for _, s := range w.Stores {
		if s.Owner >= 0 {
			v.Teams[s.Owner].Stores++
		}
	}
	return v
}

func (g *game) auction() {
	w := g.w
	order := g.rng.Perm(len(w.Stores))
	n := len(g.agents)
	roundMs := w.P.RoundSeconds * 1000
	for k, s := range order {
		r := &round{id: k + 1, store: s, leader: -1, visLead: -1}
		remaining := append([]int(nil), order[k+1:]...)
		sort.Ints(remaining)
		lastBid := make([]int, n) // ms-left at the last admitted attempt (server clock)
		for i := range lastBid {
			lastBid[i] = 1 << 30
		}
		type pending struct {
			team   int
			amount int64
			landMs int
		}
		var inflight []pending
		perm := make([]int, n)
		for i := range perm {
			perm[i] = i
		}
		nextPoll := roundMs
		// land delivers, in arrival order, every bid that reaches the server after time upto (ms left)
		land := func(upto int) {
			sort.SliceStable(inflight, func(a, b int) bool { return inflight[a].landMs > inflight[b].landMs })
			var keep []pending
			for _, p := range inflight {
				if p.landMs <= 0 {
					continue // landed after the deadline
				}
				if p.landMs <= upto {
					keep = append(keep, p) // still on the wire
					continue
				}
				if lastBid[p.team]-p.landMs < w.P.BidCooldownMs {
					continue
				}
				lastBid[p.team] = p.landMs
				if p.amount <= r.high || p.team == r.leader || p.amount > w.Cash[p.team] || p.amount < w.P.MinBid || p.amount > w.P.MaxBid {
					continue
				}
				owned := 0
				for _, st := range w.Stores {
					if st.Owner == p.team {
						owned++
					}
				}
				if owned >= w.P.MaxStoresPerTeam {
					continue
				}
				r.high, r.leader = p.amount, p.team
			}
			inflight = keep
		}
		for ms := roundMs; ms > 0; ms -= g.cfg.SliceMs {
			land(ms)
			if ms <= nextPoll {
				r.visHigh, r.visLead = r.high, r.leader
				nextPoll -= g.cfg.PollMs
			}
			g.rng.Shuffle(n, func(a, b int) { perm[a], perm[b] = perm[b], perm[a] })
			for _, i := range perm {
				v := agent.AuctionView{WorldView: g.worldView(i), Remaining: remaining, SafeMs: g.cfg.SafeMs,
					Closed: g.closed,
					Open:   []agent.Round{{ID: r.id, Store: r.store, HighBid: r.visHigh, Leader: r.visLead, MsLeft: ms}}}
				bids, acts := g.agents[i].OnAuction(v)
				for _, b := range bids {
					if b.RoundID != r.id {
						continue
					}
					inflight = append(inflight, pending{team: i, amount: b.Amount, landMs: ms - g.lat[i]})
				}
				for _, a := range acts {
					if a.Kind == agent.SetPrice {
						w.SetPrice(i, a.Store, a.Price)
					}
				}
			}
		}
		land(0) // bids still on the wire that reach the server before the deadline
		cr := agent.ClosedRound{Store: s, Winner: -1, HighBid: r.high}
		if r.leader >= 0 && w.Cash[r.leader] >= r.high {
			w.Stores[s].Owner = r.leader
			w.Cash[r.leader] -= r.high
			g.paid[r.leader] += r.high
			cr.Winner, cr.Price = r.leader, r.high
		}
		g.closed = append(g.closed, cr)
	}
	// let every agent see the final ownership (prices for the last store)
	for i, a := range g.agents {
		v := agent.AuctionView{WorldView: g.worldView(i), SafeMs: g.cfg.SafeMs, Closed: g.closed}
		_, acts := a.OnAuction(v)
		for _, x := range acts {
			if x.Kind == agent.SetPrice {
				w.SetPrice(i, x.Store, x.Price)
			}
		}
	}
}

func (g *game) tickView(i int) agent.TickView {
	w := g.w
	v := agent.TickView{WorldView: g.worldView(i), Tick: w.Tick, Contracts: w.LiveContracts(i)}
	for s, st := range w.Stores {
		if st.Owner == i {
			v.Mine = append(v.Mine, agent.OwnStore{ID: s, Stock: st.Stock, Price: st.Price})
		}
	}
	return v
}

func (g *game) apply(i int, acts []agent.Action) {
	w := g.w
	for _, a := range acts {
		switch a.Kind {
		case agent.Cancel:
			w.Cancel(i, a.ContractID)
		}
	}
	for _, a := range acts {
		switch a.Kind {
		case agent.Submit:
			w.Submit(i, a.Supplier, a.Store, a.Qty, a.Price, a.Dur)
		case agent.SetPrice:
			w.SetPrice(i, a.Store, a.Price)
		}
	}
}

func (g *game) play() {
	w := g.w
	n := len(g.agents)
	perm := make([]int, n)
	for i := range perm {
		perm[i] = i
	}
	for {
		g.rng.Shuffle(n, func(a, b int) { perm[a], perm[b] = perm[b], perm[a] })
		if w.Tick < w.P.PlayingTicks {
			for _, i := range perm {
				g.apply(i, g.agents[i].OnTick(g.tickView(i)))
			}
		}
		if w.Tick >= w.P.PlayingTicks {
			return
		}
		w.Step()
		for s, st := range w.Stores {
			if st.Owner >= 0 {
				g.units[st.Owner] += int64(w.Last[s].Sold)
				g.lost[st.Owner] += int64(w.Last[s].Lost)
			}
		}
	}
}

// CostReport breaks down one team's supply spending after a game (for diagnostics).
type CostReport struct {
	Spent, ExpiredQueued, Refunded, FinalValue int64
	Delivered, Lost                            int64
	ByOffer                                    map[int64]int64 // offered price -> units*ticks bought
	Contracts                                  int
}

// Costs summarises team's contracts in a finished world.
func Costs(w *twin.World, team int, lost []int64) CostReport {
	r := CostReport{ByOffer: map[int64]int64{}}
	for _, c := range w.Contracts {
		if c.Team != team {
			continue
		}
		r.Contracts++
		cost := c.Offer * int64(c.Qty) * int64(c.Dur)
		r.Spent += cost
		r.ByOffer[c.Offer] += int64(c.Qty) * int64(c.Dur)
		if c.Status == twin.Expired && c.Start < 0 {
			r.ExpiredQueued += cost
		}
		if c.Status == twin.Queued || c.Status == twin.Active {
			r.FinalValue += twin.Refund(c, w.Tick, w.P.CancelPenaltyPct)
		}
	}
	if lost != nil {
		r.Lost = lost[team]
	}
	return r
}
