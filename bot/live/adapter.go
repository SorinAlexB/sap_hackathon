package live

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"runtime/pprof"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"spicerush/agent"
	"spicerush/agent/estimator"
	"spicerush/twin"
)

// Options configure a Runner.
type Options struct {
	Ticks  int     // playing ticks (not in the API; from the organisers)
	DPC, K float64 // announced demand settings (the bot calibrates them anyway)
	TickMs int
	Log    func(kind string, fields map[string]interface{}) // decision/request log; may be nil
}

// Runner plays one game as one team. All state is owned by the loop goroutine in Run;
// network work runs in goroutines that post closures back to it.
type Runner struct {
	C     *Client
	Bot   agent.Agent
	O     Options
	Clock *Clock
	Exec  *Executor

	P twin.Params

	ctx  context.Context
	msgs chan func()
	bids chan agent.Bid

	teamName string
	me       int
	teams    []string
	teamIdx  map[string]int

	storeID     []int64
	storeIdx    map[int64]int
	storeByName map[string]int
	shelf       []int
	storeZones  [][]int
	zones       []agent.ZoneInfo
	supID       []int64
	supIdx      map[int64]int
	supPrice    []int64
	supCap      []int
	supUsed     []int

	phase     string
	joined    string // phase when this process started: PLAYING means a restart mid-game
	tick      int
	owner     []int
	rating    []float64
	cash      []int64
	revenue   []int64
	openEv    map[int64]*AuctionEvent
	seen      []bool
	closed    []agent.ClosedRound
	mineStock map[int]int
	lastPrice map[int]int64
	contracts []ContractState

	waiting                          bool
	waitTick                         int
	waitSince                        time.Time
	gotZone, gotMarket, gotContracts bool
	playStarted, watcher, finished   bool
	lastSlice, lastLB                time.Time
	lbInFlight                       bool
	beat                             atomic.Int64 // unix ms of the main loop's last iteration
	rebuilt                          bool         // the world was re-read when the auction started
	closedAt                         time.Time    // when the last auction round closed (older balance polls are stale)
	waitNote                         bool         // "waiting for the next game" was reported
	lastTickAt                       time.Time
	tickGap                          time.Duration // smoothed time between tick events
	supInFlight                      bool
}

// fallback is how long to wait for a tick's zone/market/contracts events before planning anyway:
// half a tick, between 15 and 250 ms.
func (r *Runner) fallback() time.Duration {
	f := 250 * time.Millisecond
	if r.tickGap > 0 && r.tickGap/2 < f {
		f = r.tickGap / 2
	}
	if f < 15*time.Millisecond {
		f = 15 * time.Millisecond
	}
	return f
}

// NewRunner wires a runner. Requests feed the clock's RTT estimate and the log.
func NewRunner(c *Client, bot agent.Agent, o Options) *Runner {
	r := &Runner{C: c, Bot: bot, O: o, Clock: NewClock(), Exec: NewExecutor(c)}
	r.Exec.Log = o.Log
	c.Trace = func(method, path string, status int, took time.Duration, err error) {
		if method == "GET" && path != "/stream" && status == 200 {
			r.Clock.ObserveRTT(took)
		}
		if o.Log != nil && (err != nil || method != "GET") {
			f := map[string]interface{}{"method": method, "path": path, "status": status, "ms": took.Milliseconds()}
			if err != nil {
				f["err"] = err.Error()
			}
			o.Log("http", f)
		}
	}
	return r
}

func (r *Runner) logf(kind string, f map[string]interface{}) {
	if r.O.Log != nil {
		r.O.Log(kind, f)
	}
}

func (r *Runner) post(f func()) {
	select {
	case r.msgs <- f:
	case <-r.ctx.Done():
	}
}

// Run plays until the game finishes or ctx is cancelled.
func (r *Runner) Run(ctx context.Context) error {
	r.ctx = ctx
	r.msgs = make(chan func(), 256)
	r.bids = make(chan agent.Bid, 16)
	events := r.C.Stream(ctx)
	if err := r.bootstrap(ctx); err != nil {
		return err
	}
	go r.bidLoop(ctx)
	go r.watchdog(ctx)
	tk := time.NewTicker(25 * time.Millisecond)
	defer tk.Stop()
	for !r.finished {
		r.beat.Store(time.Now().UnixMilli())
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-events:
			if !ok {
				return nil
			}
			batch := []Event{ev}
		drain: // take everything already queued, so a burst of ticks is planned once, for the newest
			for len(batch) < 512 {
				select {
				case more, ok := <-events:
					if !ok {
						break drain
					}
					batch = append(batch, more)
				default:
					break drain
				}
			}
			r.handleBatch(batch)
		case f := <-r.msgs:
			f()
		case now := <-tk.C:
			r.onTimer(now)
		}
	}
	return nil
}

// watchdog dumps every goroutine's stack once if the main loop stops turning for 10 s, so a
// freeze can be diagnosed from the bot's stderr.
func (r *Runner) watchdog(ctx context.Context) {
	r.beat.Store(time.Now().UnixMilli())
	dumped := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
		quiet := time.Now().UnixMilli() - r.beat.Load()
		if quiet > 10000 && !dumped {
			dumped = true
			r.logf("STALL", map[string]interface{}{"quietMs": quiet})
			fmt.Fprintf(os.Stderr, "STALL: main loop quiet for %d ms; goroutines:\n", quiet)
			pprof.Lookup("goroutine").WriteTo(os.Stderr, 2)
		} else if quiet < 10000 {
			dumped = false
		}
	}
}

func (r *Runner) bootstrap(ctx context.Context) error {
	me, err := r.C.Me(ctx)
	if err != nil {
		return fmt.Errorf("GET /teams/me: %w", err)
	}
	st, err := r.C.GameState(ctx)
	if err != nil {
		return fmt.Errorf("GET /game/state: %w", err)
	}
	r.teamName, r.phase, r.tick, r.joined = me.TeamName, st.Phase, st.Tick, st.Phase
	r.teamIdx = map[string]int{}
	for n := range st.TeamDisplayNames {
		if n != "Spectator" {
			r.teams = append(r.teams, n)
		}
	}
	if _, ok := st.TeamDisplayNames[me.TeamName]; !ok {
		r.teams = append(r.teams, me.TeamName)
	}
	sort.Strings(r.teams)
	for i, n := range r.teams {
		r.teamIdx[n] = i
	}
	r.me = r.teamIdx[me.TeamName]
	r.cash, r.revenue = make([]int64, len(r.teams)), make([]int64, len(r.teams))
	r.cash[r.me] = me.Balance

	sort.Slice(st.Stores, func(a, b int) bool { return st.Stores[a].ID < st.Stores[b].ID })
	n := len(st.Stores)
	r.storeIdx, r.storeByName = map[int64]int{}, map[string]int{}
	r.storeID, r.shelf = make([]int64, n), make([]int, n)
	r.owner, r.rating, r.seen = make([]int, n), make([]float64, n), make([]bool, n)
	for i, s := range st.Stores {
		r.storeID[i], r.storeIdx[s.ID], r.storeByName[s.Name] = s.ID, i, i
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	errs := make([]error, n)
	for i := range st.Stores {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			d, err := r.C.Store(ctx, r.storeID[i])
			errs[i], r.shelf[i] = err, d.ShelfCapacity
		}(i)
	}
	wg.Wait()
	for _, e := range errs {
		if e != nil {
			return fmt.Errorf("GET /stores: %w", e)
		}
	}
	sort.Slice(st.Zones, func(a, b int) bool { return st.Zones[a].ID < st.Zones[b].ID })
	r.storeZones = make([][]int, n)
	for zi, z := range st.Zones {
		zone := agent.ZoneInfo{ID: zi, Pop: z.Population}
		for _, sid := range z.StoreIDs {
			if si, ok := r.storeIdx[sid]; ok {
				zone.Stores = append(zone.Stores, si)
				r.storeZones[si] = append(r.storeZones[si], zi)
			}
		}
		sort.Ints(zone.Stores)
		r.zones = append(r.zones, zone)
	}
	sups, err := r.C.Suppliers(ctx)
	if err != nil {
		return fmt.Errorf("GET /suppliers: %w", err)
	}
	sort.Slice(sups, func(a, b int) bool { return sups[a].ID < sups[b].ID })
	r.supIdx = map[int64]int{}
	for i, s := range sups {
		r.supID = append(r.supID, s.ID)
		r.supIdx[s.ID] = i
		r.supPrice = append(r.supPrice, s.PricePerUnit)
		r.supCap = append(r.supCap, s.CapacityPerTick)
		r.supUsed = append(r.supUsed, s.UsedCapacity)
	}

	p := twin.DefaultParams()
	as := st.AuctionSettings
	if as.MaxStoresPerTeam > 0 {
		p.MaxStoresPerTeam = as.MaxStoresPerTeam
	}
	if as.BidCooldownMs > 0 {
		p.BidCooldownMs = as.BidCooldownMs
	}
	if as.RoundDurationSeconds > 0 {
		p.RoundSeconds = as.RoundDurationSeconds
	}
	if as.MinBid > 0 {
		p.MinBid = as.MinBid
	}
	if as.MaxBid > 0 {
		p.MaxBid = as.MaxBid
	}
	if as.StartingBalance > 0 {
		p.StartingBalance = as.StartingBalance
	}
	p.PlayingTicks = r.O.Ticks
	if r.O.DPC > 0 {
		p.DPC = r.O.DPC
	}
	if r.O.K > 0 {
		p.K = r.O.K
	}
	if r.O.TickMs > 0 {
		p.TickMs = r.O.TickMs
	}
	r.P = p
	r.openEv, r.mineStock, r.lastPrice = map[int64]*AuctionEvent{}, map[int]int{}, map[int]int64{}
	r.applyState(&st)
	if st.Phase == "AUCTION" {
		for i, o := range r.owner {
			if o >= 0 {
				r.seen[i] = true // sold before we connected; unsold earlier rounds remain unknown
			}
		}
	}
	sup := make([]map[string]interface{}, len(r.supID))
	for i := range r.supID {
		sup[i] = map[string]interface{}{"price": r.supPrice[i], "cap": r.supCap[i]}
	}
	r.logf("lobby", map[string]interface{}{"team": r.teamName, "me": r.me, "teams": len(r.teams), "stores": n,
		"zones": len(r.zones), "suppliers": len(r.supID), "phase": st.Phase, "params": p,
		"teamNames": r.teams, "storeIDs": r.storeID, "supIDs": r.supID, "shelf": r.shelf, "zoneInfo": r.zones, "supInfo": sup})
	r.Bot.OnLobby(r.worldView())
	if r.C.Chaos != nil {
		r.C.Chaos.Active = true // faults start once the bootstrap succeeded
	}
	return nil
}

func (r *Runner) applyState(st *GameState) {
	for _, s := range st.Stores {
		i, ok := r.storeIdx[s.ID]
		if !ok {
			continue
		}
		r.rating[i] = s.Rating
		r.owner[i] = -1
		if t, ok := r.teamIdx[s.Owner]; ok && s.Owner != "" {
			r.owner[i] = t
		}
	}
}

func (r *Runner) applyLeaderboard(lb []LBEntry) {
	for _, e := range lb {
		if t, ok := r.teamIdx[e.TeamName]; ok {
			r.cash[t], r.revenue[t] = e.Balance, e.TotalRevenue
		}
	}
}

func (r *Runner) worldView() agent.WorldView {
	v := agent.WorldView{Me: r.me, P: r.P, Zones: r.zones}
	v.Stores = make([]agent.StoreInfo, len(r.storeID))
	v.Teams = make([]agent.TeamInfo, len(r.teams))
	for i := range r.storeID {
		v.Stores[i] = agent.StoreInfo{ID: i, Name: "", Shelf: r.shelf[i], Zones: r.storeZones[i], Owner: r.owner[i], Rating: r.rating[i]}
		if r.owner[i] >= 0 {
			v.Teams[r.owner[i]].Stores++
		}
	}
	for t := range v.Teams {
		v.Teams[t].Cash, v.Teams[t].Revenue = r.cash[t], r.revenue[t]
	}
	v.Suppliers = make([]agent.SupplierInfo, len(r.supID))
	for i := range r.supID {
		v.Suppliers[i] = agent.SupplierInfo{ID: i, Price: r.supPrice[i], Cap: r.supCap[i], Used: r.supUsed[i]}
	}
	return v
}

func (r *Runner) teamOf(name string) int {
	if t, ok := r.teamIdx[name]; ok && name != "" {
		return t
	}
	return -1
}

// rebuild re-reads the world (map, teams, drills) when the game turns out to differ from the one read
// at start-up, e.g. a game published after the bot connected. It keeps the stream and bot running.
func (r *Runner) rebuild() error {
	if r.C == nil {
		return fmt.Errorf("no client")
	}
	phase := r.phase
	saved := r.world()
	r.teams, r.zones, r.supID, r.supPrice, r.supCap, r.supUsed = nil, nil, nil, nil, nil, nil
	if err := r.bootstrap(r.ctx); err != nil {
		r.restore(saved) // all or nothing: keep the previous view of the world
		return err
	}
	if phase != "" && phase != "LOBBY" {
		r.phase = phase
	}
	r.joined = "LOBBY" // a rebuild is not a restart in the middle of play
	r.logf("world_rebuilt", map[string]interface{}{"stores": len(r.storeID), "teams": len(r.teams)})
	return nil
}

// worldState is everything bootstrap builds, so a failed rebuild can be undone.
type worldState struct {
	teamName, phase, joined string
	tick, me                int
	teams                   []string
	teamIdx                 map[string]int
	storeID                 []int64
	storeIdx                map[int64]int
	storeByName             map[string]int
	shelf                   []int
	storeZones              [][]int
	zones                   []agent.ZoneInfo
	supID                   []int64
	supIdx                  map[int64]int
	supPrice                []int64
	supCap, supUsed, owner  []int
	rating                  []float64
	seen                    []bool
	cash, revenue           []int64
	P                       twin.Params
	openEv                  map[int64]*AuctionEvent
	mineStock               map[int]int
	lastPrice               map[int]int64
}

func (r *Runner) world() worldState {
	return worldState{r.teamName, r.phase, r.joined, r.tick, r.me, r.teams, r.teamIdx, r.storeID, r.storeIdx, r.storeByName,
		r.shelf, r.storeZones, r.zones, r.supID, r.supIdx, r.supPrice, r.supCap, r.supUsed, r.owner, r.rating, r.seen,
		r.cash, r.revenue, r.P, r.openEv, r.mineStock, r.lastPrice}
}

func (r *Runner) restore(w worldState) {
	r.teamName, r.phase, r.joined, r.tick, r.me = w.teamName, w.phase, w.joined, w.tick, w.me
	r.teams, r.teamIdx, r.storeID, r.storeIdx, r.storeByName = w.teams, w.teamIdx, w.storeID, w.storeIdx, w.storeByName
	r.shelf, r.storeZones, r.zones, r.supID, r.supIdx = w.shelf, w.storeZones, w.zones, w.supID, w.supIdx
	r.supPrice, r.supCap, r.supUsed, r.owner, r.rating, r.seen = w.supPrice, w.supCap, w.supUsed, w.owner, w.rating, w.seen
	r.cash, r.revenue, r.P, r.openEv, r.mineStock, r.lastPrice = w.cash, w.revenue, w.P, w.openEv, w.mineStock, w.lastPrice
}

// handleBatch applies events in order and plans at most once, for the newest complete tick: when
// ticks arrive faster than we act (or in a burst after a server pause), older ticks are skipped.
func (r *Runner) handleBatch(evs []Event) {
	for _, ev := range evs {
		r.onEvent(ev)
	}
	r.maybeFire()
}

func (r *Runner) onEvent(ev Event) {
	now := time.Now()
	switch {
	case ev.Reconnected:
		r.logf("reconnected", nil)
		go func() {
			st, e1 := r.C.GameState(r.ctx)
			lb, e2 := r.C.Leaderboard(r.ctx)
			r.post(func() {
				if e1 == nil {
					r.applyState(&st)
				}
				if e2 == nil {
					r.applyLeaderboard(lb)
				}
			})
		}()
	case ev.Tick != nil:
		r.onTickEvent(ev.Tick, now)
	case ev.Auction != nil:
		r.onAuctionEvent(ev.Auction, now)
	case ev.Zone != nil:
		for _, z := range ev.Zone.Zones {
			for _, s := range z.Stores {
				if i, ok := r.storeIdx[s.StoreID]; ok {
					r.rating[i], r.owner[i] = s.Rating, r.teamOf(s.OwnerTeam)
				}
			}
		}
		r.gotZone = true
	case ev.Market != nil:
		r.mineStock = map[int]int{}
		for _, s := range ev.Market.Stores {
			if i, ok := r.storeIdx[s.StoreID]; ok {
				r.mineStock[i] = s.UsedShelfSpace
			}
		}
		r.gotMarket = true
	case ev.Contracts != nil:
		r.contracts = ev.Contracts.Contracts
		r.gotContracts = true
	}
}

func (r *Runner) onTickEvent(t *TickEvent, now time.Time) {
	r.applyLeaderboard(t.Leaderboard)
	switch t.Phase {
	case "FINISHED":
		if r.joined == "FINISHED" {
			// started between games: this is the previous game's result, keep waiting for the next one
			if !r.waitNote {
				r.waitNote = true
				r.logf("waiting", map[string]interface{}{"reason": "previous game finished"})
				slog.Info("the previous game is finished; waiting for the next one to be published")
			}
			return
		}
		for i, e := range t.Leaderboard {
			if e.TeamName == r.teamName {
				r.logf("finished", map[string]interface{}{"tick": t.Tick, "rank": i + 1, "of": len(t.Leaderboard),
					"score": e.Score, "balance": e.Balance, "revenue": e.TotalRevenue})
			}
		}
		r.finished = true
		return
	case "PLAYING":
		if r.joined == "FINISHED" {
			// a new game started playing before we saw its lobby or auction: read its world first
			if err := r.rebuild(); err != nil {
				r.logf("rebuild_failed", map[string]interface{}{"err": err.Error()})
			}
			r.rebuilt, r.joined = true, "PLAYING"
		}
		r.phase = "PLAYING"
	default:
		if r.joined == "FINISHED" {
			r.joined, r.phase, r.rebuilt = "LOBBY", t.Phase, false // a new game: re-read the world at its auction
			slog.Info("new game", "phase", t.Phase)
			return
		}
		if r.phase == "" || r.phase == "LOBBY" {
			r.phase = t.Phase
		}
		return
	}
	if !r.playStarted {
		if r.joined == "PLAYING" || r.joined == "FINISHED" {
			// A restart mid-game: never run a tick-0 plan, because the contracts already signed
			// arrive in the snapshot after this event. Act on the next complete tick instead.
			r.playStarted = true
			r.logf("rejoined", map[string]interface{}{"tick": t.Tick})
		} else {
			r.startPlaying(nil) // the watcher missed the phase change: act now
		}
	}
	if t.Tick <= r.tick && r.tick > 0 {
		return // replayed by a reconnect snapshot
	}
	if !r.lastTickAt.IsZero() {
		gap := now.Sub(r.lastTickAt)
		if r.tickGap == 0 {
			r.tickGap = gap
		} else {
			r.tickGap = (3*r.tickGap + gap) / 4
		}
	}
	r.lastTickAt = now
	r.tick = t.Tick
	r.waiting, r.waitTick, r.waitSince = true, t.Tick, now
	r.refreshSuppliersAsync()
	r.gotZone, r.gotMarket, r.gotContracts = false, false, false
	for _, e := range t.Leaderboard {
		if e.TeamName == r.teamName {
			r.logf("tick", map[string]interface{}{"tick": t.Tick, "score": e.Score, "cash": e.Balance, "revenue": e.TotalRevenue})
		}
	}
}

func (r *Runner) maybeFire() {
	if r.waiting && r.gotZone && r.gotMarket && r.gotContracts {
		r.fireTick()
	}
}

func (r *Runner) fireTick() {
	r.waiting = false
	r.runOnTick(r.waitTick, true)
}

func (r *Runner) onTimer(now time.Time) {
	if r.waiting && now.Sub(r.waitSince) > r.fallback() {
		r.fireTick()
	}
	if r.phase == "AUCTION" {
		if now.Sub(r.lastSlice) >= 50*time.Millisecond {
			r.lastSlice = now
			r.auctionSlice()
		}
		if now.Sub(r.lastLB) >= 500*time.Millisecond && !r.lbInFlight {
			r.lastLB, r.lbInFlight = now, true
			issued := now
			go func() {
				lb, err := r.C.Leaderboard(r.ctx)
				r.post(func() {
					r.lbInFlight = false
					// a poll sent before a round closed would undo the price we just deducted
					if err == nil && !issued.Before(r.closedAt) {
						r.applyLeaderboard(lb)
					}
				})
			}()
		}
	}
}

// ---- auction ----

func (r *Runner) onAuctionEvent(a *AuctionEvent, now time.Time) {
	i, ok := r.storeByName[a.StoreName]
	starting := r.phase != "PLAYING" && r.phase != "AUCTION"
	if !ok || starting && !r.rebuilt {
		// The game may have been published (or its map changed) after this process read the world:
		// re-read map, teams and drills before acting, or every round would name unknown stores.
		r.rebuilt = true
		if err := r.rebuild(); err != nil {
			r.logf("rebuild_failed", map[string]interface{}{"err": err.Error()})
		}
		i, ok = r.storeByName[a.StoreName]
		if !ok {
			r.logf("unknown_store", map[string]interface{}{"store": a.StoreName})
			return
		}
	}
	if starting {
		// the auction just started: the server assigned every team the starting balance, but our
		// copy still holds the LOBBY balance (0). Without this the first round is valued with no cash.
		for t := range r.cash {
			if r.cash[t] == 0 {
				r.cash[t] = r.P.StartingBalance
			}
		}
		r.lastLB = time.Time{} // poll the real balances at once
	}
	if r.phase != "PLAYING" {
		r.phase = "AUCTION"
	}
	r.seen[i] = true
	if a.Status == "OPEN" {
		if _, known := r.openEv[a.RoundID]; !known {
			r.Clock.ObserveRound(a.EndsAtEpochMs, r.P.RoundSeconds, now)
		}
		r.openEv[a.RoundID] = a
		r.maybeArmWatcher()
		return
	}
	delete(r.openEv, a.RoundID)
	prev := append([]int64(nil), r.cash...)
	r.closedAt = now
	if a.WinOutcome == "HIGH_BIDDER" {
		// apply the result now: the next round opens within milliseconds, and planning it with the
		// pre-auction cash and store count once spent the whole balance and left nothing for stock
		if w := r.teamOf(a.CurrentLeader); w >= 0 {
			r.owner[i] = w
			r.cash[w] -= a.CurrentHighBid
		}
	}
	go func() {
		st, e1 := r.C.GameState(r.ctx)
		lb, e2 := r.C.Leaderboard(r.ctx)
		r.post(func() {
			cr := agent.ClosedRound{Store: i, Winner: -1, HighBid: a.CurrentHighBid}
			if e1 == nil {
				r.applyState(&st)
				cr.Winner = r.owner[i]
			} else if a.WinOutcome == "HIGH_BIDDER" {
				cr.Winner = r.teamOf(a.CurrentLeader)
			}
			if e2 == nil {
				r.applyLeaderboard(lb)
			}
			if cr.Winner >= 0 {
				cr.Price = prev[cr.Winner] - r.cash[cr.Winner]
				if cr.Price <= 0 && a.WinOutcome == "HIGH_BIDDER" {
					cr.Price = a.CurrentHighBid
				}
			}
			r.closed = append(r.closed, cr)
			r.logf("closed", map[string]interface{}{"store": a.StoreName, "idx": i, "winner": cr.Winner, "price": cr.Price,
				"high": a.CurrentHighBid, "outcome": a.WinOutcome, "mine": cr.Winner == r.me})
		})
	}()
}

func (r *Runner) auctionView() agent.AuctionView {
	v := agent.AuctionView{WorldView: r.worldView(), SafeMs: r.Clock.SafeMs()}
	nowMs := r.Clock.ServerNowMs()
	ids := make([]int64, 0, len(r.openEv))
	for id := range r.openEv {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool { return ids[a] < ids[b] })
	for _, id := range ids {
		a := r.openEv[id]
		left := int(a.EndsAtEpochMs - nowMs)
		if left <= 0 {
			continue
		}
		v.Open = append(v.Open, agent.Round{ID: int(a.RoundID), Store: r.storeByName[a.StoreName], HighBid: a.CurrentHighBid,
			Leader: r.teamOf(a.CurrentLeader), MsLeft: left})
	}
	for i, s := range r.seen {
		if !s {
			v.Remaining = append(v.Remaining, i)
		}
	}
	v.Closed = append([]agent.ClosedRound(nil), r.closed...)
	return v
}

func (r *Runner) auctionSlice() {
	nowMs := r.Clock.ServerNowMs()
	for _, a := range r.openEv {
		if a.EndsAtEpochMs <= nowMs && nowMs-a.EndsAtEpochMs < 1500 {
			return // a round has ended but its result has not arrived: do not plan on stale balances
		}
	}
	bids, acts := r.Bot.OnAuction(r.auctionView())
	for _, b := range bids {
		select {
		case r.bids <- b:
		default:
			r.logf("bid_dropped", map[string]interface{}{"round": b.RoundID, "amount": b.Amount})
		}
	}
	if len(acts) > 0 {
		r.runActions(0, acts)
	}
}

var haveRe = regexp.MustCompile(`INSUFFICIENT_FUNDS.*have (\d+)`)

// bidLoop is the only sender of bids: the 500 ms cooldown applies to the whole team.
func (r *Runner) bidLoop(ctx context.Context) {
	var last time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case b := <-r.bids:
			cool := time.Duration(r.P.BidCooldownMs+30) * time.Millisecond
			if wait := cool - time.Since(last); wait > 0 {
				select {
				case <-time.After(wait):
				case <-ctx.Done():
					return
				}
			}
			last = time.Now()
			err := r.C.Bid(ctx, int64(b.RoundID), b.Amount)
			f := map[string]interface{}{"round": b.RoundID, "amount": b.Amount}
			if err != nil {
				f["err"] = err.Error()
				if m := haveRe.FindStringSubmatch(err.Error()); m != nil {
					// the server told us our real balance: trust it over our copy
					if have, e := strconv.ParseInt(m[1], 10, 64); e == nil {
						r.post(func() { r.cash[r.me] = have })
					}
				}
			}
			r.logf("bid_sent", f)
		}
	}
}

// maybeArmWatcher starts the tick-0 watcher once the last store is on offer: contracts must
// be sent the moment PLAYING begins, before the first tick event.
func (r *Runner) maybeArmWatcher() {
	if r.watcher {
		return
	}
	for _, s := range r.seen {
		if !s {
			return
		}
	}
	r.watcher = true
	var deadline int64
	for _, a := range r.openEv {
		if a.EndsAtEpochMs > deadline {
			deadline = a.EndsAtEpochMs
		}
	}
	probeStore, probeSup := int64(0), int64(0)
	for i, o := range r.owner {
		if o == r.me {
			probeStore = r.storeID[i]
			break
		}
	}
	if len(r.supID) > 0 {
		best := 0
		for i := range r.supID {
			if r.supPrice[i] < r.supPrice[best] {
				best = i
			}
		}
		probeSup = r.supID[best]
	}
	probeOffer := int64(0)
	if probeSup != 0 {
		probeOffer = r.supPrice[r.supIdx[probeSup]]
	}
	start := r.Clock.LocalTime(deadline).Add(-300 * time.Millisecond)
	go func() {
		select {
		case <-time.After(time.Until(start)):
		case <-r.ctx.Done():
			return
		}
		give := time.Now().Add(time.Until(r.Clock.LocalTime(deadline)) + 15*time.Second)
		for time.Now().Before(give) && r.ctx.Err() == nil {
			st, err := r.C.GameState(r.ctx)
			if err == nil && st.Phase == "PLAYING" {
				var lb []LBEntry
				var me Me
				limit := 0
				var wg sync.WaitGroup
				wg.Add(3)
				go func() { defer wg.Done(); lb, _ = r.C.Leaderboard(r.ctx) }()
				go func() { defer wg.Done(); me, _ = r.C.Me(r.ctx) }()
				go func() {
					defer wg.Done()
					if probeStore == 0 || r.O.Ticks >= 50000 {
						return
					}
					// an over-long contract is rejected for free and the error names the cap
					err := r.C.SubmitContract(r.ctx, ContractRequest{SupplierID: probeSup, StoreID: probeStore,
						QuantityPerTick: 1, OfferedPrice: probeOffer, DurationTicks: 100000})
					if ae, ok := err.(*APIError); ok {
						limit, _ = estimator.ParseDurationLimit(ae.Message)
					}
				}()
				wg.Wait()
				r.post(func() { r.startPlaying(&playData{st: &st, lb: lb, me: &me, limit: limit}) })
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
}

type playData struct {
	st    *GameState
	lb    []LBEntry
	me    *Me
	limit int
}

// ---- playing ----

func (r *Runner) startPlaying(d *playData) {
	if r.playStarted {
		return
	}
	r.playStarted, r.phase = true, "PLAYING"
	if d != nil {
		r.applyState(d.st)
		r.applyLeaderboard(d.lb)
		if d.me != nil && d.me.TeamName == r.teamName {
			r.cash[r.me] = d.me.Balance
		}
		if d.limit > 0 {
			r.applyLimit(d.limit)
		}
	}
	r.tick = 0
	r.runOnTick(0, false)
}

// applyLimit makes the bot's contract cap match the server's. The game length is not in the
// API; a mismatch with --ticks is logged loudly and the server's cap wins.
func (r *Runner) applyLimit(limit int) {
	if twin.MaxDuration(r.P) == limit {
		r.logf("ticks_confirmed", map[string]interface{}{"limit": limit, "ticks": r.P.PlayingTicks})
		return
	}
	guess := 10*limit + 5
	if limit == 1 {
		guess = 10
	}
	r.logf("TICKS_MISMATCH", map[string]interface{}{"limit": limit, "flag": r.P.PlayingTicks, "using": guess})
	fmt.Printf("WARNING: server contract limit %d does not match --ticks %d; using %d\n", limit, r.P.PlayingTicks, guess)
	r.P.PlayingTicks = guess
}

// refreshSuppliersAsync updates drill usage in the background; planning never waits for it and
// uses the latest known values (at worst one tick old).
func (r *Runner) refreshSuppliersAsync() {
	if r.supInFlight || r.C == nil {
		return
	}
	r.supInFlight = true
	go func() {
		ctx, cancel := context.WithTimeout(r.ctx, 1500*time.Millisecond)
		defer cancel()
		sups, err := r.C.Suppliers(ctx)
		r.post(func() {
			r.supInFlight = false
			if err != nil {
				return
			}
			for _, s := range sups {
				if i, ok := r.supIdx[s.ID]; ok {
					r.supUsed[i] = s.UsedCapacity
				}
			}
		})
	}()
}

func (r *Runner) tickView(tick int, refresh bool) agent.TickView {
	_ = refresh // drill usage is refreshed asynchronously on every tick event
	v := agent.TickView{WorldView: r.worldView(), Tick: tick}
	for i, o := range r.owner {
		if o == r.me {
			v.Mine = append(v.Mine, agent.OwnStore{ID: i, Stock: r.mineStock[i], Price: r.lastPrice[i]})
		}
	}
	v.Contracts = r.contractList(tick)
	return v
}

func (r *Runner) contractList(tick int) []twin.Contract {
	var out []twin.Contract
	for _, c := range r.contracts {
		if c.Status != "QUEUED" && c.Status != "ACTIVE" || r.Exec.Cancelled(c.ContractID) {
			continue
		}
		si, ok1 := r.storeIdx[c.StoreID]
		sj, ok2 := r.supIdx[c.SupplierID]
		if !ok1 || !ok2 {
			continue
		}
		tc := twin.Contract{ID: int(c.ContractID), Team: r.me, Supplier: sj, Store: si, Qty: c.QuantityPerTick,
			Offer: c.OfferedPrice, Dur: c.DurationTicks, End: int(c.EndTick), Submitted: int(c.EndTick) - c.DurationTicks,
			Start: -1, Status: twin.Queued}
		if c.StartTick != nil {
			tc.Start = int(*c.StartTick)
		}
		if c.Status == "ACTIVE" {
			tc.Status = twin.Active
		}
		out = append(out, tc)
	}
	for _, p := range r.Exec.Reconcile(r.contracts, tick) {
		si, ok1 := r.storeIdx[p.StoreID]
		sj, ok2 := r.supIdx[p.SupplierID]
		if !ok1 || !ok2 {
			continue
		}
		out = append(out, twin.Contract{ID: -1, Team: r.me, Supplier: sj, Store: si, Qty: p.Qty, Offer: p.Offer, Dur: p.Dur,
			Submitted: p.Tick, End: p.Tick + p.Dur, Start: -1, Status: twin.Queued})
	}
	return out
}

// logState records the end-of-tick state for tools/crosscheck: everything the twin must reproduce.
func (r *Runner) logState(tick int) {
	if r.O.Log == nil {
		return
	}
	stock := map[string]int{}
	for i, n := range r.mineStock {
		stock[fmt.Sprint(i)] = n
	}
	var cs []map[string]interface{}
	for _, c := range r.contracts {
		si, ok1 := r.storeIdx[c.StoreID]
		sj, ok2 := r.supIdx[c.SupplierID]
		if !ok1 || !ok2 {
			continue
		}
		start := int64(-1)
		if c.StartTick != nil {
			start = *c.StartTick
		}
		cs = append(cs, map[string]interface{}{"id": c.ContractID, "store": si, "sup": sj, "qty": c.QuantityPerTick,
			"offer": c.OfferedPrice, "dur": c.DurationTicks, "end": c.EndTick, "start": start, "status": c.Status})
	}
	r.logf("state", map[string]interface{}{"tick": tick, "cash": append([]int64(nil), r.cash...),
		"rating": append([]float64(nil), r.rating...), "owner": append([]int(nil), r.owner...), "stock": stock, "contracts": cs})
}

func (r *Runner) runOnTick(tick int, refresh bool) {
	r.logState(tick)
	v := r.tickView(tick, refresh)
	start := time.Now()
	acts := r.Bot.OnTick(v)
	r.logf("plan", map[string]interface{}{"tick": tick, "ms": float64(time.Since(start).Microseconds()) / 1000,
		"gapMs": r.tickGap.Milliseconds(), "actions": len(acts)})
	r.runActions(tick, acts)
}

func (r *Runner) toReqs(acts []agent.Action) []Req {
	var out []Req
	for _, a := range acts {
		switch a.Kind {
		case agent.SetPrice:
			if a.Store >= 0 && a.Store < len(r.storeID) && a.Price >= 1 {
				out = append(out, Req{Kind: a.Kind, StoreID: r.storeID[a.Store], Price: a.Price})
			}
		case agent.Submit:
			if a.Store >= 0 && a.Store < len(r.storeID) && a.Supplier >= 0 && a.Supplier < len(r.supID) && a.Qty > 0 && a.Dur > 0 {
				out = append(out, Req{Kind: a.Kind, StoreID: r.storeID[a.Store], SupplierID: r.supID[a.Supplier], Qty: a.Qty, Dur: a.Dur, Price: a.Price})
			}
		case agent.Cancel:
			out = append(out, Req{Kind: a.Kind, ContractID: int64(a.ContractID)})
		}
	}
	return out
}

func (r *Runner) runActions(tick int, acts []agent.Action) {
	reqs := r.toReqs(acts)
	if len(reqs) == 0 {
		return
	}
	r.Exec.Register(tick, reqs) // synchronously: the next plan must see these orders
	go func() {
		res := r.Exec.Do(r.ctx, tick, reqs)
		r.post(func() {
			for _, x := range res {
				if x.Req.Kind == agent.SetPrice && x.OK() {
					r.lastPrice[r.storeIdx[x.Req.StoreID]] = x.Req.Price
				}
			}
		})
	}()
}
