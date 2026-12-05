package live

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"spicerush/agent"
	"spicerush/twin"
)

func fixture(t *testing.T, name string, out interface{}) {
	b, err := os.ReadFile(filepath.Join("..", "..", "tools", "fixtures", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// Every captured real API response must decode with no zero-valued required field.
func TestFixturesDecode(t *testing.T) {
	var st GameState
	fixture(t, "get_game_state_lobby", &st)
	if st.Phase != "LOBBY" || len(st.Stores) == 0 || len(st.Zones) == 0 || len(st.Zones[0].StoreIDs) == 0 ||
		st.Zones[0].Population == 0 || st.AuctionSettings.BidCooldownMs != 500 || st.AuctionSettings.MaxStoresPerTeam != 2 ||
		st.AuctionSettings.RoundDurationSeconds == 0 || st.AuctionSettings.StartingBalance == 0 || len(st.TeamDisplayNames) == 0 {
		t.Errorf("game state: %+v", st.AuctionSettings)
	}
	var tk TickEvent
	fixture(t, "sse_tick", &tk)
	if tk.Phase == "" || len(tk.Leaderboard) == 0 || tk.Leaderboard[0].TeamName == "" {
		t.Errorf("tick %+v", tk)
	}
	var ao, ac AuctionEvent
	fixture(t, "sse_auction_open", &ao)
	fixture(t, "sse_auction_closed", &ac)
	if ao.RoundID == 0 || ao.StoreName == "" || ao.EndsAtEpochMs == 0 || ao.Status != "OPEN" || ac.WinOutcome != "HIGH_BIDDER" || ac.CurrentLeader == "" {
		t.Errorf("auction %+v %+v", ao, ac)
	}
	var mk MarketEvent
	fixture(t, "sse_market", &mk)
	if len(mk.Stores) == 0 || mk.Stores[0].StoreID == 0 || mk.Stores[0].ShelfCapacity == 0 {
		t.Errorf("market %+v", mk)
	}
	var cs ContractsEvent
	fixture(t, "sse_contracts", &cs)
	if len(cs.Contracts) == 0 || cs.Contracts[0].ContractID == 0 || cs.Contracts[0].StartTick == nil || cs.Contracts[0].EndTick == 0 {
		t.Errorf("contracts %+v", cs)
	}
	var zs ZoneStatsEvent
	fixture(t, "sse_zone-stats", &zs)
	if len(zs.Zones) == 0 || zs.Zones[0].Population == 0 || len(zs.Zones[0].Stores) == 0 || zs.Zones[0].Stores[0].StoreID == 0 {
		t.Errorf("zone stats %+v", zs)
	}
	var sup []Supplier
	fixture(t, "get_suppliers", &sup)
	if len(sup) != 7 || sup[0].PricePerUnit == 0 || sup[0].CapacityPerTick == 0 {
		t.Errorf("suppliers %+v", sup)
	}
	var lb []LBEntry
	fixture(t, "get_leaderboard_auction", &lb)
	if len(lb) == 0 || lb[0].Balance == 0 {
		t.Errorf("leaderboard %+v", lb)
	}
	var sd StoreDetail
	fixture(t, "get_store_own", &sd)
	if sd.ShelfCapacity == 0 || sd.Owner == "" {
		t.Errorf("store %+v", sd)
	}
}

func TestClientIntegerBodiesAndErrors(t *testing.T) {
	var body string
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		switch {
		case strings.HasPrefix(r.URL.Path, "/stores/") && atomic.AddInt32(&hits, 1) == 1:
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(429)
			io.WriteString(w, `{"error":"slow down","code":"RATE","retryAfterMs":50}`)
		case r.URL.Path == "/auction/bid":
			w.WriteHeader(400)
			io.WriteString(w, `{"error":"Insufficient balance: have 1, bid 2","code":"INSUFFICIENT_FUNDS"}`)
		default:
			w.WriteHeader(200)
		}
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "k")
	ctx := context.Background()
	if err := c.SubmitContract(ctx, ContractRequest{SupplierID: 2, StoreID: 15, QuantityPerTick: 10, OfferedPrice: 18, DurationTicks: 5}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, `"offeredPrice":18`) || strings.Contains(body, ".") {
		t.Errorf("body must hold integers only: %s", body)
	}
	if err := c.SetPrice(ctx, 7, 44); err != nil || !strings.Contains(body, `"price":44`) || strings.Contains(body, ".") {
		t.Errorf("price %v %s", err, body)
	}
	if atomic.LoadInt32(&hits) != 2 { // 429 once, then retried successfully
		t.Errorf("expected one retry after 429, got %d requests", hits)
	}
	err := c.Bid(ctx, 1, 2)
	ae, ok := err.(*APIError)
	if !ok || ae.Status != 400 || ae.Code != "INSUFFICIENT_FUNDS" || IsNoResponse(err) {
		t.Errorf("bid error %#v", err)
	}
	srv.Close()
	if err := c.SetPrice(ctx, 7, 44); !IsNoResponse(err) {
		t.Errorf("closed server must be a no-response error, got %v", err)
	}
}

// sseServer sends the given payloads on each connection; conns counts connections.
func sseServer(t *testing.T, perConn func(n int, w http.ResponseWriter, f http.Flusher) bool) (*httptest.Server, *int32) {
	var conns int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(atomic.AddInt32(&conns, 1))
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		f := w.(http.Flusher)
		f.Flush()
		if perConn(n, w, f) {
			<-r.Context().Done()
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &conns
}

func send(w http.ResponseWriter, f http.Flusher, name string, v interface{}) {
	b, _ := json.Marshal(v)
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, b)
	f.Flush()
}

func TestStreamNeverDropsAuctionEvents(t *testing.T) {
	srv, _ := sseServer(t, func(_ int, w http.ResponseWriter, f http.Flusher) bool {
		for i := 1; i <= 100; i++ {
			send(w, f, "auction", AuctionEvent{RoundID: int64(i), Status: "OPEN", StoreName: "s"})
		}
		return true
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := NewClient(srv.URL, "k").Stream(ctx)
	time.Sleep(200 * time.Millisecond) // a slow consumer
	for i := 1; i <= 100; i++ {
		select {
		case ev := <-ch:
			if ev.Auction == nil || ev.Auction.RoundID != int64(i) {
				t.Fatalf("event %d: %+v", i, ev)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("event %d never arrived", i)
		}
	}
}

// Review Focus 2: the stream drops mid-auction; it reconnects and marks the new connection.
func TestStreamReconnects(t *testing.T) {
	srv, conns := sseServer(t, func(n int, w http.ResponseWriter, f http.Flusher) bool {
		send(w, f, "auction", AuctionEvent{RoundID: int64(n), Status: "OPEN", StoreName: "s"})
		return n >= 2 // the first connection ends right after one event
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := NewClient(srv.URL, "k").Stream(ctx)
	var got []string
	deadline := time.After(5 * time.Second)
	for len(got) < 3 {
		select {
		case ev := <-ch:
			if ev.Reconnected {
				got = append(got, "reconnected")
			} else if ev.Auction != nil {
				got = append(got, fmt.Sprint("round", ev.Auction.RoundID))
			}
		case <-deadline:
			t.Fatalf("got %v", got)
		}
	}
	if strings.Join(got, ",") != "round1,reconnected,round2" || atomic.LoadInt32(conns) != 2 {
		t.Errorf("events %v conns %d", got, *conns)
	}
}

// A server 700 ms ahead of the local clock, 80 ms one-way latency, events seen 0-250 ms after
// a round opens: the safe send time must land 150-400 ms before the true deadline.
func TestClockSafeSendTime(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	skew := 700 * time.Millisecond
	k := NewClock()
	local0 := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	var deadline int64
	for i := 0; i < 12; i++ {
		open := local0.Add(time.Duration(i) * 10 * time.Second).Add(skew) // server time
		recv := open.Add(-skew).Add(80*time.Millisecond + time.Duration(rng.Intn(250))*time.Millisecond)
		deadline = open.Add(10 * time.Second).UnixMilli()
		k.ObserveRound(deadline, 10, recv)
		k.ObserveRTT(160 * time.Millisecond)
	}
	trueLocalDeadline := time.UnixMilli(deadline).Add(-skew)
	lead := trueLocalDeadline.Sub(k.SafeSendTime(deadline))
	if lead < 150*time.Millisecond || lead > 400*time.Millisecond {
		t.Errorf("send lands %v before the true deadline", lead)
	}
	if ms := k.SafeMs(); ms < 250 || ms > 400 {
		t.Errorf("SafeMs %d", ms)
	}
	// before any round was seen the margin is wider
	if NewClock().SafeMs() <= k.SafeMs() {
		t.Error("cold clock must be more cautious")
	}
}

// Review Focus 3: a submit that times out but succeeds must not be ordered twice.
func TestExecutorIdempotentSubmit(t *testing.T) {
	var mu sync.Mutex
	var order []string
	contracts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		order = append(order, r.Method+" "+r.URL.Path)
		mu.Unlock()
		if r.Method == "POST" {
			time.Sleep(300 * time.Millisecond) // slower than the client timeout
			mu.Lock()
			contracts++
			mu.Unlock()
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "k")
	c.Timeout = 100 * time.Millisecond
	e := NewExecutor(c)
	res := e.Do(context.Background(), 5, []Req{
		{Kind: agent.Submit, StoreID: 15, SupplierID: 2, Qty: 10, Dur: 5, Price: 18},
		{Kind: agent.Cancel, ContractID: 9},
		{Kind: agent.Cancel, ContractID: -1}, // a synthetic pending contract: never sent
		{Kind: agent.SetPrice, StoreID: 15, Price: 44},
	})
	time.Sleep(400 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if contracts != 1 {
		t.Fatalf("server created %d contracts", contracts)
	}
	if len(order) != 3 || order[0] != "DELETE /contracts/9" {
		t.Errorf("cancels must go first and synthetic ones never: %v", order)
	}
	unknown := 0
	for _, r := range res {
		if r.Unknown {
			unknown++
		}
	}
	if unknown != 1 || len(e.Pending()) != 1 || !e.Cancelled(9) {
		t.Errorf("unknown %d pending %v", unknown, e.Pending())
	}
	// the next contracts event shows it: the pending entry is confirmed and cleared
	cs := []ContractState{{ContractID: 4, SupplierID: 2, StoreID: 15, QuantityPerTick: 10, OfferedPrice: 18, DurationTicks: 5, EndTick: 10, Status: "QUEUED"}}
	if p := e.Reconcile(cs, 6); len(p) != 0 {
		t.Errorf("still pending: %v", p)
	}
}

func TestExecutorPendingExpiresAndRejectionsDrop(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		io.WriteString(w, `{"error":"Contract duration must not exceed the limit of 5 ticks"}`)
	}))
	defer srv.Close()
	e := NewExecutor(NewClient(srv.URL, "k"))
	res := e.Do(context.Background(), 3, []Req{{Kind: agent.Submit, StoreID: 1, SupplierID: 1, Qty: 1, Dur: 99, Price: 18}})
	if res[0].Status != 400 || res[0].Unknown || len(e.Pending()) != 0 {
		t.Errorf("a clean rejection creates nothing: %+v pending %v", res[0], e.Pending())
	}
	e.pend = append(e.pend, pendingSubmit{StoreID: 1, SupplierID: 1, Qty: 1, Dur: 5, Offer: 18, Tick: 3})
	if len(e.Reconcile(nil, 5)) != 1 || len(e.Reconcile(nil, 6)) != 0 {
		t.Error("an unconfirmed submit is forgotten after three ticks")
	}
}

// testRunner builds a Runner with a small world: 3 stores, 2 zones, 2 drills, 2 teams (me = 1).
func testRunner() *Runner {
	r := &Runner{O: Options{Ticks: 50}}
	r.Clock, r.Exec = NewClock(), NewExecutor(nil)
	r.me, r.teams = 1, []string{"A", "B"}
	r.teamName = "B"
	r.teamIdx = map[string]int{"A": 0, "B": 1}
	r.storeID = []int64{10, 11, 12}
	r.storeIdx = map[int64]int{10: 0, 11: 1, 12: 2}
	r.storeByName = map[string]int{"s10": 0, "s11": 1, "s12": 2}
	r.shelf = []int{300, 300, 400}
	r.storeZones = [][]int{{0}, {0, 1}, {1}}
	r.zones = []agent.ZoneInfo{{ID: 0, Pop: 200, Stores: []int{0, 1}}, {ID: 1, Pop: 100, Stores: []int{1, 2}}}
	r.supID, r.supIdx = []int64{5, 6}, map[int64]int{5: 0, 6: 1}
	r.supPrice, r.supCap, r.supUsed = []int64{18, 24}, []int{500, 500}, []int{0, 0}
	r.owner, r.rating, r.seen = []int{-1, 1, -1}, []float64{3, 3.1, 3}, make([]bool, 3)
	r.cash, r.revenue = []int64{90000, 80000}, []int64{0, 0}
	r.openEv, r.mineStock, r.lastPrice = map[int64]*AuctionEvent{}, map[int]int{}, map[int]int64{}
	r.P = twin.DefaultParams()
	r.P.PlayingTicks = 50
	return r
}

func TestContractMappingAndSyntheticPending(t *testing.T) {
	r := testRunner()
	start := int64(11)
	r.contracts = []ContractState{
		{ContractID: 7, SupplierID: 5, StoreID: 11, QuantityPerTick: 10, OfferedPrice: 18, DurationTicks: 5, StartTick: &start, EndTick: 15, Status: "ACTIVE"},
		{ContractID: 8, SupplierID: 6, StoreID: 11, QuantityPerTick: 4, OfferedPrice: 25, DurationTicks: 5, EndTick: 16, Status: "QUEUED"},
		{ContractID: 9, SupplierID: 6, StoreID: 11, QuantityPerTick: 4, OfferedPrice: 25, DurationTicks: 5, EndTick: 16, Status: "EXPIRED"},
	}
	r.Exec.pend = []pendingSubmit{{StoreID: 12, SupplierID: 5, Qty: 3, Dur: 5, Offer: 19, Tick: 12}}
	got := r.contractList(12)
	if len(got) != 3 {
		t.Fatalf("%+v", got)
	}
	a := got[0]
	if a.ID != 7 || a.Store != 1 || a.Supplier != 0 || a.Start != 11 || a.End != 15 || a.Submitted != 10 || a.Status != twin.Active || a.Team != 1 {
		t.Errorf("active: %+v", a)
	}
	if q := got[1]; q.Start != -1 || q.Status != twin.Queued || q.Submitted != 11 || q.Supplier != 1 {
		t.Errorf("queued: %+v", q)
	}
	if s := got[2]; s.ID != -1 || s.Store != 2 || s.Submitted != 12 || s.End != 17 || s.Status != twin.Queued {
		t.Errorf("synthetic: %+v", s)
	}
	// 3 ticks left on an ACTIVE contract: 3 x 10 x 18 = 540, minus the 20% penalty = 432
	if v := twin.Refund(a, 13, 20); v != 432 {
		t.Errorf("refund %d", v)
	}
}

func TestAuctionViewRemainingMsLeftAndFreshSlices(t *testing.T) {
	r := testRunner()
	r.phase = "AUCTION"
	r.seen[1] = true
	r.Clock.ObserveRound(time.Now().UnixMilli()+4000, 10, time.Now().Add(-6*time.Second))
	r.openEv[3] = &AuctionEvent{RoundID: 3, StoreName: "s11", CurrentHighBid: 500, CurrentLeader: "A", EndsAtEpochMs: r.Clock.ServerNowMs() + 4000, Status: "OPEN"}
	r.closed = []agent.ClosedRound{{Store: 0, Winner: 0, Price: 100}}
	v := r.auctionView()
	if len(v.Open) != 1 || v.Open[0].ID != 3 || v.Open[0].Store != 1 || v.Open[0].Leader != 0 || v.Open[0].HighBid != 500 {
		t.Fatalf("open %+v", v.Open)
	}
	if ms := v.Open[0].MsLeft; ms < 3500 || ms > 4100 {
		t.Errorf("MsLeft %d", ms)
	}
	if len(v.Remaining) != 2 || v.Remaining[0] != 0 || v.Remaining[1] != 2 {
		t.Errorf("remaining %v", v.Remaining)
	}
	if v.Teams[0].Cash != 90000 || v.Teams[1].Stores != 1 || v.Me != 1 || v.SafeMs <= 0 {
		t.Errorf("teams %+v me %d safe %d", v.Teams, v.Me, v.SafeMs)
	}
	// views are snapshots: later changes must not leak into an old view (the bot keeps the previous one)
	old := r.worldView()
	r.rating[1] = 4.2
	r.owner[0] = 0
	if old.Stores[1].Rating != 3.1 || old.Stores[0].Owner != -1 {
		t.Error("worldView must copy mutable state")
	}
}

func TestToReqsTranslatesDenseIndices(t *testing.T) {
	r := testRunner()
	got := r.toReqs([]agent.Action{
		{Kind: agent.SetPrice, Store: 2, Price: 43},
		{Kind: agent.Submit, Store: 1, Supplier: 1, Qty: 7, Dur: 5, Price: 25},
		{Kind: agent.Cancel, ContractID: 7},
		{Kind: agent.Submit, Store: 9, Supplier: 0, Qty: 1, Dur: 5, Price: 25}, // out of range: dropped
		{Kind: agent.SetPrice, Store: 0, Price: 0},                             // invalid price: dropped
	})
	if len(got) != 3 || got[0].StoreID != 12 || got[1].StoreID != 11 || got[1].SupplierID != 6 || got[2].ContractID != 7 {
		t.Errorf("%+v", got)
	}
}

func TestApplyLimit(t *testing.T) {
	r := testRunner()
	r.applyLimit(5)
	if r.P.PlayingTicks != 50 {
		t.Error("a matching limit must keep --ticks")
	}
	r.applyLimit(180)
	if twin.MaxDuration(r.P) != 180 {
		t.Errorf("limit 180 must be honoured, ticks=%d", r.P.PlayingTicks)
	}
}

func TestChaosInjectsAfterTheServerAnswered(t *testing.T) {
	var applied int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&applied, 1)
		w.WriteHeader(200)
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "k")
	c.Chaos = NewChaos(1, 0, 1) // every request fails, half before and half after the server saw it
	if err := c.SetPrice(context.Background(), 1, 5); err != nil {
		t.Fatal("inactive chaos must not fire before the bootstrap:", err)
	}
	c.Chaos.Active = true
	unknown, seen := 0, 0
	for i := 0; i < 200; i++ {
		before := atomic.LoadInt32(&applied)
		err := c.SubmitContract(context.Background(), ContractRequest{SupplierID: 1, StoreID: 1, QuantityPerTick: 1, OfferedPrice: 1, DurationTicks: 1})
		if !IsNoResponse(err) {
			t.Fatalf("expected a no-response error, got %v", err)
		}
		unknown++
		if atomic.LoadInt32(&applied) > before {
			seen++
		}
	}
	if seen < 60 || seen > 140 {
		t.Errorf("about half of the failures must happen after the server applied the request: %d of %d", seen, unknown)
	}
}

// recBot records what the adapter shows the agent.
type recBot struct {
	ticks []agent.TickView
}

func (b *recBot) Name() string                                              { return "rec" }
func (b *recBot) OnLobby(agent.WorldView)                                   {}
func (b *recBot) OnAuction(agent.AuctionView) ([]agent.Bid, []agent.Action) { return nil, nil }
func (b *recBot) OnTick(v agent.TickView) []agent.Action                    { b.ticks = append(b.ticks, v); return nil }

// A bot restarted in the middle of PLAYING must not run a tick-0 plan before it has seen the
// contracts it already signed: it would order every store's supply a second time.
func TestRestartMidGameDoesNotReplanFromScratch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "[]") }))
	defer srv.Close()
	r := testRunner()
	r.C = NewClient(srv.URL, "k")
	bot := &recBot{}
	r.Bot = bot
	r.ctx, r.msgs = context.Background(), make(chan func(), 16)
	r.phase, r.joined, r.tick = "PLAYING", "PLAYING", 20
	start := int64(15)
	// the reconnect snapshot: tick, then market and contracts (zone-stats only comes with the next tick)
	r.handleBatch([]Event{Event{Tick: &TickEvent{Tick: 20, Phase: "PLAYING"}}})
	r.handleBatch([]Event{Event{Market: &MarketEvent{Stores: []MarketStore{{StoreID: 11, UsedShelfSpace: 90}}}}})
	r.handleOne(Event{Contracts: &ContractsEvent{Contracts: []ContractState{{ContractID: 3, SupplierID: 5, StoreID: 11, QuantityPerTick: 80,
		OfferedPrice: 18, DurationTicks: 12, StartTick: &start, EndTick: 26, Status: "ACTIVE"}}}})
	if len(bot.ticks) != 0 {
		t.Fatalf("acted on the snapshot: tick %d with %d contracts", bot.ticks[0].Tick, len(bot.ticks[0].Contracts))
	}
	// the next real tick: the bot acts once, knowing its contract and stock
	r.handleBatch([]Event{Event{Tick: &TickEvent{Tick: 21, Phase: "PLAYING"}}})
	r.handleBatch([]Event{Event{Zone: &ZoneStatsEvent{}}})
	r.handleBatch([]Event{Event{Market: &MarketEvent{Stores: []MarketStore{{StoreID: 11, UsedShelfSpace: 85}}}}})
	r.handleOne(Event{Contracts: &ContractsEvent{Contracts: []ContractState{{ContractID: 3, SupplierID: 5, StoreID: 11, QuantityPerTick: 80,
		OfferedPrice: 18, DurationTicks: 12, StartTick: &start, EndTick: 26, Status: "ACTIVE"}}}})
	if len(bot.ticks) != 1 || bot.ticks[0].Tick != 21 || len(bot.ticks[0].Contracts) != 1 || bot.ticks[0].Mine[0].Stock != 85 {
		t.Fatalf("views: %+v", bot.ticks)
	}
}

// A normal start (joined in LOBBY) whose watcher missed the phase change still acts at once.
func TestMissedWatcherStillPlansTickZero(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "[]") }))
	defer srv.Close()
	r := testRunner()
	r.C = NewClient(srv.URL, "k")
	bot := &recBot{}
	r.Bot = bot
	r.ctx, r.msgs = context.Background(), make(chan func(), 16)
	r.phase, r.joined = "AUCTION", "LOBBY"
	r.handleBatch([]Event{Event{Tick: &TickEvent{Tick: 1, Phase: "PLAYING"}}})
	if len(bot.ticks) != 1 || bot.ticks[0].Tick != 0 {
		t.Fatalf("expected an immediate tick-0 plan, got %+v", bot.ticks)
	}
}

// In LOBBY every balance is 0; the auction start assigns the starting balance. The first round
// must be valued with that cash, not with the stale LOBBY balance.
func TestAuctionStartAssumesStartingBalance(t *testing.T) {
	r := testRunner()
	r.phase = "LOBBY"
	r.cash = []int64{0, 0}
	r.P.StartingBalance = 100000
	r.onAuctionEvent(&AuctionEvent{RoundID: 1, StoreName: "s10", Status: "OPEN", EndsAtEpochMs: time.Now().UnixMilli() + 9000}, time.Now())
	if r.cash[0] != 100000 || r.cash[1] != 100000 || r.phase != "AUCTION" {
		t.Errorf("cash %v phase %s", r.cash, r.phase)
	}
	v := r.auctionView()
	if v.Teams[v.Me].Cash != 100000 {
		t.Errorf("view cash %d", v.Teams[v.Me].Cash)
	}
}

// Ticks can arrive in a burst (a server catching up after a pause). The plan for the next tick
// must see the orders of the previous one even while they are still in flight.
func TestBurstOfTicksDoesNotOrderTwice(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond) // the order is still in flight when the next tick is planned
		w.WriteHeader(200)
	}))
	defer srv.Close()
	r := testRunner()
	r.C = NewClient(srv.URL, "k")
	r.Exec = NewExecutor(r.C)
	r.ctx, r.msgs = context.Background(), make(chan func(), 16)
	r.runActions(12, []agent.Action{{Kind: agent.Submit, Store: 1, Supplier: 0, Qty: 310, Dur: 3, Price: 19}})
	got := r.contractList(13)
	if len(got) != 1 || got[0].ID != -1 || got[0].Qty != 310 || got[0].Store != 1 {
		t.Fatalf("the in-flight order must be visible to the next plan: %+v", got)
	}
}

// A burst of ticks (faster than we act, or a server catching up) is planned once, for the newest
// tick, and the plan sees that tick's data.
func TestBurstPlansOnlyTheNewestTick(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "[]") }))
	defer srv.Close()
	r := testRunner()
	r.C = NewClient(srv.URL, "k")
	bot := &recBot{}
	r.Bot = bot
	r.ctx, r.msgs = context.Background(), make(chan func(), 64)
	r.phase, r.joined, r.playStarted, r.tick = "PLAYING", "LOBBY", true, 11
	var burst []Event
	for tk := 12; tk <= 14; tk++ {
		burst = append(burst, Event{Tick: &TickEvent{Tick: tk, Phase: "PLAYING"}}, Event{Zone: &ZoneStatsEvent{}},
			Event{Market: &MarketEvent{Stores: []MarketStore{{StoreID: 11, UsedShelfSpace: 100 + tk}}}},
			Event{Contracts: &ContractsEvent{}})
	}
	r.handleBatch(burst)
	if len(bot.ticks) != 1 || bot.ticks[0].Tick != 14 || bot.ticks[0].Mine[0].Stock != 114 {
		t.Fatalf("want one plan for tick 14 with its stock, got %d plans: %+v", len(bot.ticks), bot.ticks)
	}
}

func TestFallbackFollowsTheTickSpeed(t *testing.T) {
	r := testRunner()
	if r.fallback() != 250*time.Millisecond {
		t.Errorf("no tick seen yet: %v", r.fallback())
	}
	r.tickGap = 30 * time.Millisecond
	if r.fallback() != 15*time.Millisecond {
		t.Errorf("30 ms ticks: %v", r.fallback())
	}
	r.tickGap = 2 * time.Second
	if r.fallback() != 250*time.Millisecond {
		t.Errorf("2 s ticks: %v", r.fallback())
	}
}

// handleOne delivers a single event the way the loop does (a batch of one).
func (r *Runner) handleOne(ev Event) { r.handleBatch([]Event{ev}) }

func TestChaosAddsLatency(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer srv.Close()
	c := NewClient(srv.URL, "k")
	start := time.Now()
	c.SetPrice(context.Background(), 1, 5)
	fast := time.Since(start)
	c.Chaos = NewChaos(0, 0, 1)
	c.Chaos.LatencyMs = 150
	start = time.Now()
	c.SetPrice(context.Background(), 1, 5)
	if slow := time.Since(start); slow < 150*time.Millisecond || fast > 100*time.Millisecond {
		t.Errorf("without latency %v, with 150 ms latency %v", fast, slow)
	}
}

// The bot started before the game was published (or the map changed): an auction round names a
// store the bot has never seen. It must re-read the world and play the round, not ignore it.
func TestUnknownStoreTriggersWorldRebuild(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/teams/me":
			io.WriteString(w, `{"teamName":"B","displayName":"B","balance":0}`)
		case "/game/state":
			io.WriteString(w, `{"phase":"AUCTION","tick":0,"auctionSettings":{"bidCooldownMs":500,"maxBid":1000000,
			  "maxStoresPerTeam":2,"minBid":1,"roundDurationSeconds":10,"startingBalance":100000},
			  "teamDisplayNames":{"A":"A","B":"B"},
			  "stores":[{"id":99,"name":"Fresh Market","rating":3,"owner":null},{"id":98,"name":"Other Market","rating":3,"owner":null}],
			  "zones":[{"id":7,"name":"Z","population":300,"storeIds":[98,99]}]}`)
		case "/stores/99", "/stores/98":
			io.WriteString(w, `{"id":99,"name":"Fresh Market","rating":3,"shelfCapacity":400}`)
		case "/suppliers":
			io.WriteString(w, `[{"id":1,"name":"D","pricePerUnit":18,"capacityPerTick":500,"usedCapacity":0}]`)
		default:
			io.WriteString(w, "[]")
		}
	}))
	defer srv.Close()
	r := testRunner() // knows stores s10, s11, s12 only
	r.C = NewClient(srv.URL, "k")
	r.Bot = &recBot{}
	r.ctx, r.msgs = context.Background(), make(chan func(), 16)
	r.phase = "LOBBY"
	r.onAuctionEvent(&AuctionEvent{RoundID: 5, StoreName: "Fresh Market", Status: "OPEN", EndsAtEpochMs: time.Now().UnixMilli() + 9000}, time.Now())
	i, ok := r.storeByName["Fresh Market"]
	if !ok || len(r.storeID) != 2 || r.phase != "AUCTION" || !r.seen[i] || r.openEv[5] == nil {
		t.Fatalf("world not rebuilt: stores %v phase %s", r.storeID, r.phase)
	}
	if v := r.auctionView(); len(v.Open) != 1 || v.Teams[v.Me].Cash != 100000 {
		t.Errorf("the round must be playable: %+v", v.Open)
	}
}

// Live game 15: we won the first store at 33,937 and the next round opened 3 ms later. The bot
// planned that round with the pre-auction 100,000 and no store, so its must-win shot spent the whole
// balance and left nothing for stock. The closed event must update cash and owner at once, and a
// balance poll sent before the close must not undo it.
func TestClosedRoundAppliesAtOnce(t *testing.T) {
	r := testRunner()
	r.C = NewClient("http://127.0.0.1:1", "k") // the async refresh fails: only the event counts
	r.ctx, r.msgs = context.Background(), make(chan func(), 16)
	r.phase, r.rebuilt = "AUCTION", true
	r.cash = []int64{100000, 100000}
	r.owner = []int{-1, -1, -1}
	pollSent := time.Now()
	now := pollSent.Add(10 * time.Millisecond)
	r.onAuctionEvent(&AuctionEvent{RoundID: 129, StoreName: "s10", Status: "CLOSED", WinOutcome: "HIGH_BIDDER",
		CurrentLeader: "B", CurrentHighBid: 33937}, now)
	v := r.auctionView()
	if v.Teams[1].Cash != 66063 || v.Teams[1].Stores != 1 || r.owner[0] != 1 {
		t.Fatalf("result not applied: cash %d stores %d", v.Teams[1].Cash, v.Teams[1].Stores)
	}
	if !pollSent.Before(r.closedAt) {
		t.Errorf("a balance poll sent before the close must count as stale")
	}
}

func TestInsufficientFundsMessageGivesBalance(t *testing.T) {
	m := haveRe.FindStringSubmatch("HTTP 400 INSUFFICIENT_FUNDS Insufficient balance: have 66063, bid 68144")
	if m == nil || m[1] != "66063" {
		t.Fatalf("%v", m)
	}
}

// Started between games: the stream's first tick is the previous game's FINISHED result. The bot
// must keep waiting for the next game instead of exiting.
func TestStartedBetweenGamesWaits(t *testing.T) {
	r := testRunner()
	r.joined, r.phase = "FINISHED", "FINISHED"
	r.onTickEvent(&TickEvent{Tick: 500, Phase: "FINISHED"}, time.Now())
	if r.finished {
		t.Fatal("exited on the previous game's result")
	}
	r.onTickEvent(&TickEvent{Tick: 0, Phase: "LOBBY"}, time.Now())
	if r.joined != "LOBBY" || r.phase != "LOBBY" || r.rebuilt {
		t.Fatalf("new game not recognised: joined %s phase %s", r.joined, r.phase)
	}
	r.onTickEvent(&TickEvent{Tick: 500, Phase: "FINISHED"}, time.Now())
	if !r.finished {
		t.Fatal("the new game's end must stop the bot")
	}
}
