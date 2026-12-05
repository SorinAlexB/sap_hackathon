package sim

import (
	"reflect"
	"testing"

	"spicerush/agent"
	"spicerush/twin"
)

// scripted is a test agent driven by closures.
type scripted struct {
	name    string
	auction func(v agent.AuctionView) ([]agent.Bid, []agent.Action)
	tick    func(v agent.TickView) []agent.Action
}

func (s *scripted) Name() string            { return s.name }
func (s *scripted) OnLobby(agent.WorldView) {}
func (s *scripted) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	if s.auction == nil {
		return nil, nil
	}
	return s.auction(v)
}
func (s *scripted) OnTick(v agent.TickView) []agent.Action {
	if s.tick == nil {
		return nil
	}
	return s.tick(v)
}

func tinyMap(stores int) MapSpec {
	var m MapSpec
	m.Name = "tiny"
	var ids []int
	for i := 0; i < stores; i++ {
		m.Stores = append(m.Stores, struct {
			Name  string `json:"name"`
			Shelf int    `json:"shelf"`
		}{"s", 300})
		ids = append(ids, i)
	}
	m.Zones = append(m.Zones, struct {
		Name   string `json:"name"`
		Pop    int    `json:"pop"`
		Stores []int  `json:"stores"`
	}{"z", 300, ids})
	m.Suppliers = append(m.Suppliers, struct {
		Name  string `json:"name"`
		Price int64  `json:"price"`
		Cap   int    `json:"cap"`
	}{"d", 20, 1000})
	return m
}

func params(ticks, roundS int) twin.Params {
	p := twin.DefaultParams()
	p.PlayingTicks, p.RoundSeconds = ticks, roundS
	return p
}

// bidOnce bids amount on the first round only, at the first slice.
func bidOnce(amount int64) func(agent.AuctionView) ([]agent.Bid, []agent.Action) {
	done := false
	return func(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
		if done || len(v.Open) == 0 || v.Open[0].ID != 0 {
			return nil, nil
		}
		done = true
		return []agent.Bid{{RoundID: 0, Amount: amount}}, nil
	}
}

func TestSingleBidderWinsOtherIsDNQ(t *testing.T) {
	r := Run(Config{Map: tinyMap(1), P: params(5, 1), Seed: 1},
		[]agent.Agent{&scripted{name: "a", auction: bidOnce(5000)}, &scripted{name: "b"}})
	if len(r.Stores[0]) != 1 || r.AuctionSpend[0] != 5000 || r.NetWorth[0] != 95000 || r.DNQ[0] {
		t.Errorf("winner: %+v", r)
	}
	if !r.DNQ[1] || r.NetWorth[1] != 100000 {
		t.Errorf("loser: %+v", r)
	}
}

func TestAuctionRules(t *testing.T) {
	// leader cannot raise; equal bid rejected; late bid expires
	calls := 0
	a := &scripted{name: "a", auction: func(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
		if len(v.Open) == 0 {
			return nil, nil
		}
		calls++
		switch calls {
		case 1:
			return []agent.Bid{{RoundID: 0, Amount: 100}}, nil
		case 12: // 550 ms later, past the cooldown: raising while leading must be rejected
			return []agent.Bid{{RoundID: 0, Amount: 200}}, nil
		}
		if v.Open[0].MsLeft == 50 { // arrives 30 ms later -> still in time, but cooldown ok
			return nil, nil
		}
		return nil, nil
	}}
	bcalls := 0
	b := &scripted{name: "b", auction: func(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
		if len(v.Open) == 0 {
			return nil, nil
		}
		bcalls++
		if bcalls == 3 {
			return []agent.Bid{{RoundID: 0, Amount: 100}}, nil // equal -> rejected
		}
		if v.Open[0].MsLeft == 50 {
			return []agent.Bid{{RoundID: 0, Amount: 5000}}, nil // latency 80 -> arrives after the deadline
		}
		return nil, nil
	}}
	r := Run(Config{Map: tinyMap(1), P: params(3, 1), Seed: 2, LatencyMs: []int{30, 80}}, []agent.Agent{a, b})
	if len(r.Stores[0]) != 1 || r.AuctionSpend[0] != 100 {
		t.Errorf("a should win at 100: %+v", r)
	}
	if r.Stats[0].BidRejects != 1 || r.Stats[1].BidRejects != 1 || r.Stats[1].ExpiredBids != 1 {
		t.Errorf("stats %+v", r.Stats)
	}
}

func TestStoreCapAndFallback(t *testing.T) {
	// a bids on every round; cap is 2, so the third store goes to b's lower bid
	every := func(amount int64) func(agent.AuctionView) ([]agent.Bid, []agent.Action) {
		seen := map[int]bool{}
		return func(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
			if len(v.Open) == 0 || seen[v.Open[0].ID] {
				return nil, nil
			}
			seen[v.Open[0].ID] = true
			return []agent.Bid{{RoundID: v.Open[0].ID, Amount: amount}}, nil
		}
	}
	// b waits one poll so it bids below a
	r := Run(Config{Map: tinyMap(3), P: params(3, 1), Seed: 3, LatencyMs: []int{10, 400}},
		[]agent.Agent{&scripted{name: "a", auction: every(1000)}, &scripted{name: "b", auction: every(1)}})
	if len(r.Stores[0]) != 2 || len(r.Stores[1]) != 1 || r.AuctionSpend[1] != 1 {
		t.Errorf("%+v", r)
	}
	// unaffordable top bid falls back to the next bidder at closing
	p := params(3, 1)
	r = Run(Config{Map: tinyMap(2), P: p, Seed: 4, LatencyMs: []int{10, 400}},
		[]agent.Agent{&scripted{name: "a", auction: every(60000)}, &scripted{name: "b", auction: every(70000)}})
	// both stores: b outbids a each time (70000 > 60000) but can pay only once
	if len(r.Stores[1]) != 1 || len(r.Stores[0]) != 1 || r.AuctionSpend[0] != 60000 {
		t.Errorf("fallback: %+v", r)
	}
}

func TestViewsExposeOnlyPublicFields(t *testing.T) {
	allowed := map[string][]string{
		"StoreInfo":    {"ID", "Name", "Shelf", "Zones", "Owner", "Rating"},
		"SupplierInfo": {"ID", "Price", "Cap", "Used"},
		"TeamInfo":     {"Cash", "Revenue", "Stores"},
	}
	for _, v := range []interface{}{agent.StoreInfo{}, agent.SupplierInfo{}, agent.TeamInfo{}} {
		ty := reflect.TypeOf(v)
		var got []string
		for i := 0; i < ty.NumField(); i++ {
			got = append(got, ty.Field(i).Name)
		}
		if !reflect.DeepEqual(got, allowed[ty.Name()]) {
			t.Errorf("%s exposes %v", ty.Name(), got)
		}
	}
	// rivals' stock, prices and contracts never appear in a TickView
	var seen agent.TickView
	a := &scripted{name: "a", auction: bidOnce(10), tick: func(v agent.TickView) []agent.Action { seen = v; return nil }}
	Run(Config{Map: tinyMap(2), P: params(3, 1), Seed: 5}, []agent.Agent{a, &scripted{name: "b"}})
	if len(seen.Mine) != 1 || seen.Stores[seen.Mine[0].ID].Owner != 0 {
		t.Errorf("own stores: %+v", seen.Mine)
	}
	for _, c := range seen.Contracts {
		if c.Team != 0 {
			t.Error("foreign contract leaked")
		}
	}
}

// trader buys every store it can for 1 and then runs a fixed-price, fixed-quantity business.
func trader(name string) *scripted {
	return &scripted{name: name,
		auction: func(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
			if len(v.Open) == 0 || v.Open[0].Leader == v.Me || v.Open[0].MsLeft > 600 {
				return nil, nil
			}
			return []agent.Bid{{RoundID: v.Open[0].ID, Amount: v.Open[0].HighBid + 1}}, nil
		},
		tick: func(v agent.TickView) []agent.Action {
			var out []agent.Action
			for _, s := range v.Mine {
				if s.Price == 0 {
					out = append(out, agent.Action{Kind: agent.SetPrice, Store: s.ID, Price: 44})
				}
				if v.Tick%4 == 0 {
					out = append(out, agent.Action{Kind: agent.Submit, Store: s.ID, Supplier: v.Tick % len(v.Suppliers), Qty: 40,
						Price: v.Suppliers[v.Tick%len(v.Suppliers)].Price, Dur: twin.MaxDuration(v.P)})
				}
			}
			return out
		}}
}

func TestDefaultMapLoadsAndIsDeterministic(t *testing.T) {
	m, err := LoadMap("testdata/default.json")
	if err != nil {
		t.Fatal(err)
	}
	capTotal := 0
	for _, s := range m.Suppliers {
		capTotal += s.Cap
	}
	if len(m.Stores) != 24 || len(m.Zones) != 8 || len(m.Suppliers) != 7 || capTotal != 5027 {
		t.Fatalf("default map: %d %d %d %d", len(m.Stores), len(m.Zones), len(m.Suppliers), capTotal)
	}
	run := func() Result {
		var ag []agent.Agent
		for i := 0; i < 8; i++ {
			ag = append(ag, trader("t"))
		}
		return Run(Config{Map: m, P: params(50, 1), Seed: 42, JitterMs: 40}, ag)
	}
	a, b := run(), run()
	if !reflect.DeepEqual(a, b) {
		t.Error("same seed must give the same result")
	}
	owned := 0
	for i := range a.Stores {
		owned += len(a.Stores[i])
		if a.NetWorth[i] <= 100000 {
			t.Errorf("trader %d should profit, got %d", i, a.NetWorth[i])
		}
	}
	if owned != 16 {
		t.Errorf("8 teams x 2 slots should own 16 stores, got %d", owned)
	}
}

func bigMap(teams int) MapSpec {
	m := tinyMap(0)
	m.Zones = nil
	for i := 0; i < teams*3; i++ {
		m.Stores = append(m.Stores, struct {
			Name  string `json:"name"`
			Shelf int    `json:"shelf"`
		}{"s", 400})
	}
	for z := 0; z < teams*3/4; z++ {
		m.Zones = append(m.Zones, struct {
			Name   string `json:"name"`
			Pop    int    `json:"pop"`
			Stores []int  `json:"stores"`
		}{"z", 440, []int{z * 4, z*4 + 1, z*4 + 2, z*4 + 3}})
	}
	m.Suppliers[0].Cap = 100000
	return m
}

func BenchmarkLongGame20Teams(b *testing.B) {
	m := bigMap(20)
	for i := 0; i < b.N; i++ {
		var ag []agent.Agent
		for j := 0; j < 20; j++ {
			ag = append(ag, trader("t"))
		}
		Run(Config{Map: m, P: params(1800, 1), Seed: int64(i), SliceMs: 100}, ag)
	}
}
