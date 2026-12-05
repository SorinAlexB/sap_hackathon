// Package sim runs full games (auction + playing) between Agents on top of the twin.
package sim

import (
	"encoding/json"
	"math/rand"
	"os"
	"sort"

	"spicerush/agent"
	"spicerush/twin"
)

// MapSpec is a map as emitted by tools/mapgen.py.
type MapSpec struct {
	Name   string `json:"name"`
	Teams  int    `json:"teams"` // intended number of teams; 0 = stores/3
	Stores []struct {
		Name  string `json:"name"`
		Shelf int    `json:"shelf"`
	} `json:"stores"`
	Zones []struct {
		Name   string `json:"name"`
		Pop    int    `json:"pop"`
		Stores []int  `json:"stores"`
	} `json:"zones"`
	Suppliers []struct {
		Name  string `json:"name"`
		Price int64  `json:"price"`
		Cap   int    `json:"cap"`
	} `json:"suppliers"`
}

// LoadMap reads a MapSpec JSON file.
func LoadMap(path string) (MapSpec, error) {
	var m MapSpec
	b, err := os.ReadFile(path)
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(b, &m)
}

// Config describes one game.
type Config struct {
	Map       MapSpec
	P         twin.Params
	Seed      int64
	LatencyMs []int        // per agent; nil = 30 ms for all
	JitterMs  int          // extra uniform latency per bid
	SliceMs   int          // auction time step, default 50
	PollMs    int          // auction broadcast interval, default 250
	ViewP     *twin.Params // parameters shown to agents; nil = the truth
	Trace     bool
}

// AgentStats are per-team diagnostics for a game.
type AgentStats struct {
	StockoutTicks int // owned-store ticks (from tick 2) with unmet willing demand
	LostUnits     int // delivered units discarded for lack of shelf
	UnitsSold     int
	Rejected      int // rejected PLAYING actions
	BidRejects    int
	ExpiredBids   int // bids that arrived after the deadline
}

// TraceRow is one store's state after a tick.
type TraceRow struct {
	Tick, Store, Owner, Stock, Sold, Demanded int
	Price                                     int64
	Rating                                    float64
}

// Result is the outcome of a game.
type Result struct {
	NetWorth     []int64
	Stores       [][]int
	AuctionSpend []int64
	DNQ          []bool
	Stats        []AgentStats
	Closed       []agent.ClosedRound
	Trace        []TraceRow
}

func buildWorld(cfg Config, teams int) *twin.World {
	stores := make([]twin.Store, len(cfg.Map.Stores))
	for i, s := range cfg.Map.Stores {
		stores[i] = twin.Store{ID: i, Name: s.Name, Shelf: s.Shelf, Owner: -1}
	}
	zones := make([]twin.Zone, len(cfg.Map.Zones))
	for i, z := range cfg.Map.Zones {
		zones[i] = twin.Zone{ID: i, Name: z.Name, Pop: z.Pop, Stores: append([]int(nil), z.Stores...)}
	}
	sups := make([]twin.Supplier, len(cfg.Map.Suppliers))
	for i, s := range cfg.Map.Suppliers {
		sups[i] = twin.Supplier{ID: i, Name: s.Name, Price: s.Price, Cap: s.Cap}
	}
	return twin.NewWorld(cfg.P, stores, zones, sups, teams)
}

// publicView snapshots the public world once; the slices are shared by all agents.
func publicView(w *twin.World, viewP twin.Params) agent.WorldView {
	v := agent.WorldView{P: viewP}
	v.Stores = make([]agent.StoreInfo, len(w.Stores))
	v.Teams = make([]agent.TeamInfo, len(w.Cash))
	for i, s := range w.Stores {
		v.Stores[i] = agent.StoreInfo{ID: i, Name: s.Name, Shelf: s.Shelf, Zones: s.Zones, Owner: s.Owner, Rating: s.Rating}
		if s.Owner >= 0 {
			v.Teams[s.Owner].Stores++
		}
	}
	v.Zones = make([]agent.ZoneInfo, len(w.Zones))
	for i, z := range w.Zones {
		v.Zones[i] = agent.ZoneInfo{ID: i, Pop: z.Pop, Stores: z.Stores}
	}
	v.Suppliers = make([]agent.SupplierInfo, len(w.Suppliers))
	for i, s := range w.Suppliers {
		v.Suppliers[i] = agent.SupplierInfo{ID: i, Price: s.Price, Cap: s.Cap, Used: s.Used}
	}
	for t := range w.Cash {
		v.Teams[t].Cash, v.Teams[t].Revenue = w.Cash[t], w.Revenue[t]
	}
	return v
}

func applyActions(w *twin.World, team int, acts []agent.Action, st *AgentStats) {
	for _, a := range acts {
		var err error
		switch a.Kind {
		case agent.SetPrice:
			err = w.SetPrice(team, a.Store, a.Price)
		case agent.Submit:
			_, err = w.Submit(team, a.Supplier, a.Store, a.Qty, a.Price, a.Dur)
		case agent.Cancel:
			err = w.Cancel(team, a.ContractID)
		}
		if err != nil {
			st.Rejected++
		}
	}
}

// Run plays one full game.
func Run(cfg Config, agents []agent.Agent) Result {
	n := len(agents)
	rng := rand.New(rand.NewSource(cfg.Seed))
	w := buildWorld(cfg, n)
	viewP := cfg.P
	if cfg.ViewP != nil {
		viewP = *cfg.ViewP
		viewP.PlayingTicks, viewP.StartingBalance = cfg.P.PlayingTicks, cfg.P.StartingBalance
	}
	res := Result{NetWorth: make([]int64, n), Stores: make([][]int, n), AuctionSpend: make([]int64, n),
		DNQ: make([]bool, n), Stats: make([]AgentStats, n)}

	pv := publicView(w, viewP)
	for i, a := range agents {
		v := pv
		v.Me = i
		a.OnLobby(v)
	}
	res.Closed = runAuction(cfg, w, agents, rng, viewP, res.Stats)
	for t := 0; t < n; t++ {
		res.AuctionSpend[t] = cfg.P.StartingBalance - w.Cash[t]
	}
	for i, s := range w.Stores {
		if s.Owner >= 0 {
			res.Stores[s.Owner] = append(res.Stores[s.Owner], i)
		}
	}
	for t := 0; t < n; t++ {
		res.DNQ[t] = len(res.Stores[t]) == 0
	}

	order := rng.Perm(n)
	pending := make([][]agent.Action, n)
	tickViews := func() {
		pv := publicView(w, viewP)
		for i, a := range agents {
			if res.DNQ[i] {
				continue
			}
			tv := agent.TickView{WorldView: pv, Tick: w.Tick}
			tv.Me = i
			for _, s := range res.Stores[i] {
				tv.Mine = append(tv.Mine, agent.OwnStore{ID: s, Stock: w.Stores[s].Stock, Price: w.Stores[s].Price})
			}
			tv.Contracts = w.LiveContracts(i)
			pending[i] = a.OnTick(tv)
		}
	}
	tickViews()
	for w.Tick < cfg.P.PlayingTicks {
		rng.Shuffle(n, func(a, b int) { order[a], order[b] = order[b], order[a] })
		for _, i := range order {
			applyActions(w, i, pending[i], &res.Stats[i])
			pending[i] = nil
		}
		w.Step()
		for s := range w.Stores {
			o := w.Stores[s].Owner
			if o < 0 {
				continue
			}
			lt := w.Last[s]
			res.Stats[o].UnitsSold += lt.Sold
			res.Stats[o].LostUnits += lt.Lost
			if w.Tick >= 2 && lt.Sold < lt.Demanded {
				res.Stats[o].StockoutTicks++
			}
			if cfg.Trace {
				res.Trace = append(res.Trace, TraceRow{w.Tick, s, o, w.Stores[s].Stock, lt.Sold, lt.Demanded, w.Stores[s].Price, w.Stores[s].Rating})
			}
		}
		if w.Tick < cfg.P.PlayingTicks {
			tickViews()
		}
	}
	for t := 0; t < n; t++ {
		res.NetWorth[t] = w.Score(t)
	}
	return res
}

type pendingBid struct {
	at, team, seq int
	bid           agent.Bid
}

type placed struct {
	team, at int
	amount   int64
}

// runAuction runs the sequential auction with the server's validation rules.
func runAuction(cfg Config, w *twin.World, agents []agent.Agent, rng *rand.Rand, viewP twin.Params, stats []AgentStats) []agent.ClosedRound {
	n := len(agents)
	slice, poll := cfg.SliceMs, cfg.PollMs
	if slice <= 0 {
		slice = 50
	}
	if poll <= 0 {
		poll = 250
	}
	lat := func(i int) int {
		l := 30
		if cfg.LatencyMs != nil {
			l = cfg.LatencyMs[i]
		}
		if cfg.JitterMs > 0 {
			l += rng.Intn(cfg.JitterMs + 1)
		}
		return l
	}
	safe := func(i int) int {
		l := 30
		if cfg.LatencyMs != nil {
			l = cfg.LatencyMs[i]
		}
		return l + cfg.JitterMs + 100
	}
	orderStores := rng.Perm(len(w.Stores))
	owned := make([]int, n)
	lastAttempt := make([]int, n)
	for i := range lastAttempt {
		lastAttempt[i] = -1 << 30
	}
	var closed []agent.ClosedRound
	clock := 0 // global ms, so the cooldown carries across rounds
	deadline := cfg.P.RoundSeconds * 1000
	agentOrder := rng.Perm(n)
	seq := 0
	for ri, store := range orderStores {
		remaining := append([]int(nil), orderStores[ri+1:]...)
		sort.Ints(remaining)
		var bids []placed
		var high int64
		leader := -1
		shown := agent.Round{ID: ri, Store: store, Leader: -1}
		var queue []pendingBid
		pv := publicView(w, viewP)
		for t := 0; t < deadline; t += slice {
			if t%poll < slice {
				shown.HighBid, shown.Leader = high, leader
			}
			shown.MsLeft = deadline - t
			rng.Shuffle(n, func(a, b int) { agentOrder[a], agentOrder[b] = agentOrder[b], agentOrder[a] })
			for _, i := range agentOrder {
				av := agent.AuctionView{WorldView: pv, Open: []agent.Round{shown}, Remaining: remaining, Closed: closed, SafeMs: safe(i)}
				av.Me = i
				bs, acts := agents[i].OnAuction(av)
				applyActions(w, i, acts, &stats[i])
				for _, b := range bs {
					queue = append(queue, pendingBid{at: t + lat(i), team: i, seq: seq, bid: b})
					seq++
				}
			}
			sort.SliceStable(queue, func(a, b int) bool {
				if queue[a].at != queue[b].at {
					return queue[a].at < queue[b].at
				}
				return queue[a].seq < queue[b].seq
			})
			k := 0
			for _, pb := range queue {
				if pb.at >= t+slice {
					queue[k] = pb
					k++
					continue
				}
				now := clock + pb.at
				if now-lastAttempt[pb.team] < cfg.P.BidCooldownMs {
					stats[pb.team].BidRejects++
					continue
				}
				lastAttempt[pb.team] = now
				switch {
				case pb.at >= deadline:
					stats[pb.team].ExpiredBids++
				case pb.bid.RoundID != ri || pb.bid.Amount < cfg.P.MinBid || pb.bid.Amount > cfg.P.MaxBid,
					owned[pb.team] >= cfg.P.MaxStoresPerTeam, pb.bid.Amount <= high && leader >= 0,
					leader == pb.team, w.Cash[pb.team] < pb.bid.Amount:
					stats[pb.team].BidRejects++
				default:
					high, leader = pb.bid.Amount, pb.team
					bids = append(bids, placed{pb.team, pb.at, pb.bid.Amount})
				}
			}
			queue = queue[:k]
		}
		for _, pb := range queue {
			stats[pb.team].ExpiredBids++
		}
		// close: highest bid first, earliest first on ties; first eligible bidder who can pay wins
		sort.SliceStable(bids, func(a, b int) bool {
			if bids[a].amount != bids[b].amount {
				return bids[a].amount > bids[b].amount
			}
			return bids[a].at < bids[b].at
		})
		cr := agent.ClosedRound{Store: store, Winner: -1, HighBid: high}
		for _, b := range bids {
			if owned[b.team] >= cfg.P.MaxStoresPerTeam || w.Cash[b.team] < b.amount {
				continue
			}
			w.Cash[b.team] -= b.amount
			w.Stores[store].Owner = b.team
			owned[b.team]++
			cr.Winner, cr.Price = b.team, b.amount
			break
		}
		closed = append(closed, cr)
		clock += deadline
	}
	// final call so agents see the last result and can set prices before PLAYING
	pv := publicView(w, viewP)
	for i, a := range agents {
		av := agent.AuctionView{WorldView: pv, Closed: closed, SafeMs: safe(i)}
		av.Me = i
		_, acts := a.OnAuction(av)
		applyActions(w, i, acts, &stats[i])
	}
	return closed
}
