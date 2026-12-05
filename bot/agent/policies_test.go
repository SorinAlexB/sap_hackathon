package agent_test

import (
	"testing"

	"spicerush/agent"
	"spicerush/agent/auction"
	"spicerush/agent/estimator"
	"spicerush/agent/pricing"
	"spicerush/agent/supply"
	"spicerush/twin"
)

// defaultSuppliers are the bundled map's drills (avg 21.857, R = 65.571, min 18).
func defaultSuppliers() []agent.SupplierInfo {
	var out []agent.SupplierInfo
	for i, p := range []int64{23, 18, 22, 19, 23, 24, 24} {
		out = append(out, agent.SupplierInfo{ID: i, Price: p, Cap: 700})
	}
	return out
}

// oneZone builds a view with n stores in one zone of pop people; we own store 0.
func oneZone(n, pop, ticks, tick int) agent.TickView {
	p := twin.DefaultParams()
	p.PlayingTicks = ticks
	v := agent.TickView{Tick: tick}
	v.P = p
	v.Suppliers = defaultSuppliers()
	z := agent.ZoneInfo{ID: 0, Pop: pop}
	for i := 0; i < n; i++ {
		v.Stores = append(v.Stores, agent.StoreInfo{ID: i, Shelf: 400, Zones: []int{0}, Owner: i, Rating: 3})
		z.Stores = append(z.Stores, i)
	}
	v.Zones = []agent.ZoneInfo{z}
	v.Teams = make([]agent.TeamInfo, n)
	for i := range v.Teams {
		v.Teams[i] = agent.TeamInfo{Cash: 100000, Stores: 1}
	}
	v.Mine = []agent.OwnStore{{ID: 0}}
	return v
}

func TestPricingMonopolyIsStaticOptimum(t *testing.T) {
	v := oneZone(1, 100, 50, 5)
	pl := pricing.New(pricing.DefaultParams())
	got := pl.Price(v, 0, 20.4, 1<<20, nil)
	best, _ := agent.BestStaticPrice(agent.Pools(v.WorldView, 0), v.R(), 20.4, 1<<20)
	if got != best || got < 42 || got > 44 {
		t.Errorf("monopoly price %d, best static %d", got, best)
	}
}

func TestPricingParkAndScarcity(t *testing.T) {
	v := oneZone(1, 100, 50, 5)
	pl := pricing.New(pricing.DefaultParams())
	if p := pl.Price(v, 0, 20.4, 0, nil); p != 67 {
		t.Errorf("empty shelf must park at 67, got %d", p)
	}
	pools := agent.Pools(v.WorldView, 0)
	p := pl.Price(v, 0, 20.4, 30, nil)
	w, _ := twin.StoreSales(pools, p, v.R(), 1<<20)
	if w > 30 || float64(30)/float64(w) < 0.8 || p <= 43 {
		t.Errorf("stock 30: price %d gives willing %d", p, w)
	}
	// final tick: shelf stock is only worth the cheapest list price
	last := oneZone(1, 100, 50, 49)
	want, _ := agent.BestStaticPrice(agent.Pools(last.WorldView, 0), last.R(), 18, 1<<20)
	if p := pl.Price(last, 0, 30, 1<<20, nil); p != want {
		t.Errorf("salvage price %d", p)
	}
}

func TestPricingLongGameInvestsInRating(t *testing.T) {
	rivals := func(int) float64 { return 43 }
	short, long := oneZone(3, 600, 50, 2), oneZone(3, 600, 1800, 2)
	ps := pricing.New(pricing.DefaultParams()).Price(short, 0, 20.4, 1<<20, rivals)
	pl := pricing.New(pricing.DefaultParams()).Price(long, 0, 20.4, 1<<20, rivals)
	if pl >= ps || ps > 44 {
		t.Errorf("long game should undercut more: short %d long %d", ps, pl)
	}
	t.Logf("3-store zone, rivals at 43: T=50 -> %d, T=1800 -> %d", ps, pl)
}

func TestSupplyContractShape(t *testing.T) {
	sp := supply.New(supply.DefaultParams())
	v := oneZone(1, 100, 19, 0) // contract cap 1: nothing can deliver
	if plan := sp.Plan(v, map[int]float64{0: 74}); len(plan.Actions) != 0 {
		t.Errorf("T=19 must sign nothing, got %+v", plan.Actions)
	}
	v = oneZone(1, 100, 300, 0)
	plan := sp.Plan(v, map[int]float64{0: 74})
	if len(plan.Actions) == 0 {
		t.Fatal("no contract at tick 0")
	}
	a := plan.Actions[0]
	// T=300: the server caps contracts at 30 ticks, below the policy's own cap of 40
	if a.Kind != agent.Submit || a.Dur != 30 || a.Qty < 74 || a.Qty > 400 {
		t.Errorf("first contract %+v", a)
	}
	// an ACTIVE contract ending next tick is cancelled now (refund counts one more tick)
	v.Tick = 20
	v.Mine = []agent.OwnStore{{ID: 0, Stock: 200}}
	v.Contracts = []twin.Contract{{ID: 7, Supplier: 1, Store: 0, Qty: 80, Offer: 18, Dur: 12, Submitted: 9, End: 21, Start: 10, Status: twin.Active}}
	plan = sp.Plan(v, map[int]float64{0: 74})
	found := false
	for _, x := range plan.Actions {
		if x.Kind == agent.Cancel && x.ContractID == 7 {
			found = true
		}
	}
	if !found {
		t.Errorf("expected early cancel, got %+v", plan.Actions)
	}
	// last contract overruns the final tick so it is valued by the refund formula
	v = oneZone(1, 100, 300, 291)
	plan = sp.Plan(v, map[int]float64{0: 74})
	for _, x := range plan.Actions {
		if x.Kind == agent.Submit && 291+x.Dur < 301 {
			t.Errorf("last contract ends at %d", 291+x.Dur)
		}
	}
}

func TestClearingPrice(t *testing.T) {
	s := defaultSuppliers()
	if supply.ClearingPrice(s, 100) != 18 || supply.ClearingPrice(s, 1500) != 22 || supply.ClearingPrice(s, 1e9) != 24 {
		t.Error("merit order")
	}
}

// pdfPicture is the strategy PDF's example: zones D 300, A 200, B 100, C 50;
// store D in D, A in A, B in A+B, C in B+C.
func pdfPicture() agent.AuctionView {
	p := twin.DefaultParams()
	v := agent.AuctionView{}
	v.P = p
	v.Suppliers = defaultSuppliers()
	v.Zones = []agent.ZoneInfo{{ID: 0, Pop: 300, Stores: []int{0}}, {ID: 1, Pop: 200, Stores: []int{1, 2}}, {ID: 2, Pop: 100, Stores: []int{2, 3}}, {ID: 3, Pop: 50, Stores: []int{3}}}
	zones := [][]int{{0}, {1}, {1, 2}, {2, 3}}
	for i := 0; i < 4; i++ {
		v.Stores = append(v.Stores, agent.StoreInfo{ID: i, Shelf: 1000, Zones: zones[i], Owner: -1, Rating: 3})
	}
	v.Teams = []agent.TeamInfo{{Cash: 100000}, {Cash: 100000}}
	v.Remaining = []int{1, 2, 3}
	v.Open = []agent.Round{{ID: 0, Store: 0, Leader: -1, MsLeft: 1000}}
	return v
}

func TestStoreProfitRanking(t *testing.T) {
	d := auction.New(auction.DefaultParams(), 1)
	va := d.NewValuer(pdfPicture())
	pD, pB, pA, pC := va.Profit(0, -1), va.Profit(2, -1), va.Profit(1, -1), va.Profit(3, -1)
	if !(pD > pB && pB > pA && pB > pC) {
		t.Errorf("D %.0f B %.0f A %.0f C %.0f", pD, pB, pA, pC)
	}
	t.Logf("profit over the game: D %.0f B %.0f A %.0f C %.0f", pD, pB, pA, pC)
}

func TestReferencePrices(t *testing.T) {
	v := pdfPicture()
	v.Teams = []agent.TeamInfo{{Cash: 100000}} // one team, two slots, four stores
	prof := map[int]float64{0: 50000, 1: 20000, 2: 30000, 3: 10000}
	ref := auction.ReferencePrices(v, prof, 0)
	if ref[0] != 30000 || ref[2] != 10000 || ref[1] != 0 || ref[3] != 0 {
		t.Errorf("short game refs %v", ref)
	}
	prof = map[int]float64{0: 5e6, 1: 2e6, 2: 3e6, 3: 1e6}
	ref = auction.ReferencePrices(v, prof, 0)
	if s := ref[0] + ref[2]; s < 99999 || s > 100001 {
		t.Errorf("long game refs should spend the budget: %v", ref)
	}
}

func TestCalibratorRecoversParameters(t *testing.T) {
	for _, truth := range [][2]float64{{1.66, 3}, {1.5, 2}, {1.5, 3}} {
		c := estimator.NewCalibrator(1.5, 3)
		for i, price := range []int64{40, 44, 37, 46, 41} {
			cust := []int{90 + 7*i, 31}
			sold := 0
			for _, cu := range cust {
				sold += twin.Willing(twin.Pool(cu, truth[0]), price, truth[1]*21.857142857142858)
			}
			c.Add(estimator.Obs{Customers: cust, Price: price, Sold: sold, AvgList: 21.857142857142858})
		}
		b := c.Best()
		if b.DPC < truth[0]-0.02 || b.DPC > truth[0]+0.02 || b.K != truth[1] {
			t.Errorf("truth %v got %+v", truth, b)
		}
	}
	if n, ok := estimator.ParseDurationLimit("Contract duration must not exceed the limit of 5 ticks"); !ok || n != 5 {
		t.Error("parse limit")
	}
}

func TestCalibratorUsesSoldOutTicksAsLowerBounds(t *testing.T) {
	c := estimator.NewCalibrator(1.5, 3)
	avg := 21.857142857142858
	// every tick sells out at 60 units: only a lower bound on demand
	for i := 0; i < 5; i++ {
		c.Add(estimator.Obs{Customers: []int{100}, Price: 40, Sold: 60, AvgList: avg, AtLeast: true})
	}
	// pool round(100 x dpc); at 40 (R=65.57) willing reaches 60 first at dpc 1.53, so anything lower is ruled out
	if b := c.Best(); b.DPC < 1.53 {
		t.Errorf("sold-out ticks must rule out demand below the sales: %+v", b)
	}
}

// A store whose sales exceed its shelf is always "short". The contract ending next tick must
// still be cancelled when its delivery would mostly overflow: the replacement order was sized
// assuming the cancel, and units beyond the shelf are destroyed after being paid for.
func TestSupplyCancelsWhenDeliveryWouldOverflow(t *testing.T) {
	sp := supply.New(supply.DefaultParams())
	v := oneZone(1, 300, 50, 20)
	v.Stores[0].Shelf = 400
	v.Mine = []agent.OwnStore{{ID: 0, Stock: 0}}
	v.Contracts = []twin.Contract{
		{ID: 7, Supplier: 1, Store: 0, Qty: 300, Offer: 18, Dur: 3, Submitted: 18, End: 21, Start: 19, Status: twin.Active},
		{ID: 8, Supplier: 1, Store: 0, Qty: 350, Offer: 18, Dur: 3, Submitted: 19, End: 22, Start: 20, Status: twin.Active},
	}
	plan := sp.Plan(v, map[int]float64{0: 426}) // sales above the 400 shelf
	for _, a := range plan.Actions {
		if a.Kind == agent.Cancel && a.ContractID == 7 {
			return
		}
	}
	t.Errorf("contract 7 would deliver 300 into a shelf that 350 already fills to 87%%; actions %+v", plan.Actions)
}

// With a 2-tick contract cap (games under 30 ticks) a contract delivers once, at its end tick.
// It must not be cancelled one tick before that: the refund is 80% and nothing was delivered.
func TestSupplyNeverCancelsBeforeTheFirstDelivery(t *testing.T) {
	sp := supply.New(supply.DefaultParams())
	v := oneZone(1, 100, 20, 11) // T=20: contracts capped at 2 ticks
	v.Mine = []agent.OwnStore{{ID: 0, Stock: 300}}
	v.Contracts = []twin.Contract{{ID: 9, Supplier: 1, Store: 0, Qty: 100, Offer: 18, Dur: 2, Submitted: 10, End: 12, Start: 11, Status: twin.Active}}
	for _, a := range sp.Plan(v, map[int]float64{0: 74}).Actions {
		if a.Kind == agent.Cancel && a.ContractID == 9 {
			t.Fatal("cancelled a contract before its only delivery")
		}
	}
}

// A contested cheap drill far below the next one is worth part of the gap; never the whole gap.
func TestSupplyOverbidsAContestedCheapDrill(t *testing.T) {
	p := supply.DefaultParams()
	p.GapOverbid = 0.5
	sp := supply.New(p)
	v := oneZone(1, 100, 500, 5)
	v.Suppliers = []agent.SupplierInfo{{ID: 0, Price: 6, Cap: 100, Used: 90}, {ID: 1, Price: 30, Cap: 1000}}
	v.Mine = []agent.OwnStore{{ID: 0, Stock: 0}}
	plan := sp.Plan(v, map[int]float64{0: 74})
	var offer int64
	for _, a := range plan.Actions {
		if a.Kind == agent.Submit && a.Supplier == 0 {
			offer = a.Price
		}
	}
	if offer < 7 || offer > 18 {
		t.Errorf("offer on the contested 6-drill: %d, want 7..18 (6 + 0.5 x 24)", offer)
	}
	// with the rule off the offer stays at list
	sp = supply.New(supply.DefaultParams())
	for _, a := range sp.Plan(v, map[int]float64{0: 74}).Actions {
		if a.Kind == agent.Submit && a.Supplier == 0 && a.Price != 6 && supply.DefaultParams().GapOverbid == 0 {
			t.Errorf("default must keep list price, got %d", a.Price)
		}
	}
}

// The real 20-team game: we owned a store in a crowded 6-store zone (363 people) and bought a second
// store in that same zone. A store split over two 4-store zones of 287 and 500 people must rank higher.
func portfolioView() agent.AuctionView {
	p := twin.DefaultParams()
	p.PlayingTicks = 500
	v := agent.AuctionView{}
	v.P = p
	v.Suppliers = defaultSuppliers()
	v.Zones = []agent.ZoneInfo{
		{ID: 0, Pop: 363, Stores: []int{0, 1, 2, 3, 4, 5}},
		{ID: 1, Pop: 263, Stores: []int{1, 6, 7, 8}},
		{ID: 2, Pop: 287, Stores: []int{9, 10, 11, 12}},
		{ID: 3, Pop: 500, Stores: []int{9, 13, 14, 15}},
	}
	zonesOf := map[int][]int{}
	for _, z := range v.Zones {
		for _, s := range z.Stores {
			zonesOf[s] = append(zonesOf[s], z.ID)
		}
	}
	for i := 0; i < 16; i++ {
		v.Stores = append(v.Stores, agent.StoreInfo{ID: i, Shelf: 550, Zones: zonesOf[i], Owner: -1, Rating: 3})
	}
	v.Stores[0].Owner = 0
	for i := 0; i < 20; i++ {
		v.Teams = append(v.Teams, agent.TeamInfo{Cash: 90000})
	}
	v.Teams[0].Stores = 1
	for i := 1; i < 16; i++ {
		v.Remaining = append(v.Remaining, i)
	}
	return v
}

func TestPrefersSeparateUncrowdedStore(t *testing.T) {
	v := portfolioView()
	d := auction.New(auction.DefaultParams(), 1)
	va := d.NewValuer(v)
	same, apart := va.Profit(1, 0), va.Profit(9, 0)
	t.Logf("second store value: same crowded zone %.0f, separate zones %.0f", same, apart)
	if apart <= same {
		t.Errorf("the separate store must be worth more: same %.0f, apart %.0f", same, apart)
	}
}

// Two open slots: with pacing, the first purchase keeps the expected price of a second store in hand.
func TestPacingProtectsSecondStore(t *testing.T) {
	v := portfolioView()
	v.Stores[0].Owner = -1
	v.Teams[0].Stores = 0
	v.Remaining = v.Remaining[1:]
	v.Open = []agent.Round{{ID: 1, Store: 1, Leader: -1, MsLeft: 200}}
	v.SafeMs = 150
	ceil := func(rate float64) int64 {
		p := auction.DefaultParams()
		p.PacingRate = rate
		d := auction.New(p, 1)
		d.OnAuction(v)
		_, c := d.PlanForTest()
		return c
	}
	c0, c1 := ceil(0), ceil(1)
	t.Logf("first-store ceiling: no pacing %d, full pacing %d", c0, c1)
	if c1 > c0 {
		t.Errorf("pacing must never raise the ceiling")
	}
}

// Rivals that spend their cash in the simulated future leave later stores cheaper.
func TestDepletedRivalsLowerLaterPrices(t *testing.T) {
	v := portfolioView()
	for i := range v.Teams {
		v.Teams[i].Cash = 60000
	}
	d := auction.New(auction.DefaultParams(), 1)
	va := d.NewValuer(v)
	prof, ref := map[int]float64{}, map[int]float64{}
	for _, s := range v.Remaining {
		prof[s] = va.Profit(s, 0)
		ref[s] = 50000
	}
	off := d.LaterSurplusForTest(v, prof, ref, 1, 1e9)
	p := auction.DefaultParams()
	p.Depletion = true
	on := auction.New(p, 1).LaterSurplusForTest(v, prof, ref, 1, 1e9)
	if on < off {
		t.Errorf("depletion must not make later stores dearer: off %.0f on %.0f", off, on)
	}
}
