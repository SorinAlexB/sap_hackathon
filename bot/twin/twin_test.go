package twin

import (
	"math"
	"reflect"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestShopPrimitives(t *testing.T) {
	if Customers(200, 3, 6, 2) != 100 || Pool(100, 1.5) != 150 {
		t.Fatal("customers/pool")
	}
	for _, c := range []struct {
		price int64
		want  int
	}{{20, 100}, {40, 50}, {60, 0}, {61, 0}} {
		if got := Willing(150, c.price, 60); got != c.want {
			t.Errorf("Willing(150,%d,60)=%d want %d", c.price, got, c.want)
		}
	}
	if Customers(100, 0, 0, 3) != 33 {
		t.Error("zero-rating fallback")
	}
}

func TestAllocateStock(t *testing.T) {
	if got := AllocateStock(7, []int{40, 60}); !reflect.DeepEqual(got, []int{3, 4}) {
		t.Errorf("got %v", got)
	}
	if got := AllocateStock(0, []int{40, 60}); !reflect.DeepEqual(got, []int{0, 0}) {
		t.Errorf("got %v", got)
	}
	if got := AllocateStock(500, []int{40, 60}); !reflect.DeepEqual(got, []int{40, 60}) {
		t.Errorf("got %v", got)
	}
	if got := AllocateStock(1, []int{5, 5}); !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("tie should go to lower index, got %v", got)
	}
}

func TestFulfillmentDelta(t *testing.T) {
	p := DefaultParams()
	for _, c := range []struct {
		sold int
		want float64
	}{{100, 0.004}, {90, 0.002}, {80, 0}, {50, -0.015}, {0, -0.04}} {
		if got := FulfillmentDelta(p, 100, c.sold); !near(got, c.want) {
			t.Errorf("sold %d: got %v want %v", c.sold, got, c.want)
		}
	}
	if FulfillmentDelta(p, 0, 0) != 0 {
		t.Error("no demand must be neutral")
	}
}

// two stores, one zone of 200, suppliers averaging 20 (R = 60)
func manualWorld() *World {
	p := DefaultParams()
	w := NewWorld(p,
		[]Store{{ID: 0, Shelf: 1000}, {ID: 1, Shelf: 1000}},
		[]Zone{{ID: 0, Pop: 200, Stores: []int{0, 1}}},
		[]Supplier{{ID: 0, Price: 20, Cap: 100}}, 2)
	w.Stores[0].Owner, w.Stores[1].Owner = 0, 1
	return w
}

func TestManualWorkedExample(t *testing.T) {
	w := manualWorld()
	w.Stores[0].Price, w.Stores[0].Stock = 20, 80
	w.Stores[1].Price, w.Stores[1].Stock = 40, 50
	w.Step()
	if !near(w.Stores[0].Rating, 3+(27.692307692307693-20)/27.692307692307693*0.05) || !near(w.Stores[0].Rating, 3.013888888888889) {
		t.Errorf("store A rating %v", w.Stores[0].Rating)
	}
	if !near(w.Stores[1].Rating, 2.981777777777778) {
		t.Errorf("store B rating %v", w.Stores[1].Rating)
	}
	if w.Last[0].Revenue != 1600 || w.Last[1].Revenue != 2000 || w.Last[0].Demanded != 100 || w.Last[1].Demanded != 50 {
		t.Errorf("sales %+v %+v", w.Last[0], w.Last[1])
	}
	if w.Cash[0] != 101600 || w.Revenue[1] != 2000 {
		t.Error("revenue not credited")
	}
}

func TestPriceTermNeedsTwoSellers(t *testing.T) {
	w := manualWorld()
	w.Stores[0].Price, w.Stores[0].Stock = 20, 1000
	w.Stores[1].Price = 40 // no stock: sells nothing
	w.Step()
	if !near(w.Stores[0].Rating, 3.004) {
		t.Errorf("only fulfilment expected, got %v", w.Stores[0].Rating)
	}
	if !near(w.Stores[1].Rating, 2.96) {
		t.Errorf("stockout penalty expected, got %v", w.Stores[1].Rating)
	}
	d := PriceDeltas(w.P, []Sale{{0, 0, 80, 20}, {0, 1, 50, 40}})
	if !near(d[0], 0.013888888888888888) || !near(d[1], -0.022222222222222223) {
		t.Errorf("PriceDeltas %v", d)
	}
	if len(PriceDeltas(w.P, []Sale{{0, 0, 80, 20}})) != 0 {
		t.Error("single seller must have no price delta")
	}
}

func TestParkedPriceIsNeutral(t *testing.T) {
	w := manualWorld()
	w.Stores[0].Price = 61
	w.Stores[1].Owner = -1
	for i := 0; i < 5; i++ {
		w.Step()
	}
	if w.Stores[0].Rating != 3.0 {
		t.Errorf("rating %v", w.Stores[0].Rating)
	}
}

func TestRefund(t *testing.T) {
	c := Contract{Qty: 10, Offer: 50, Dur: 5, Submitted: 10, End: 15, Start: -1, Status: Queued}
	if Refund(c, 12, 20) != 2000 || Refund(c, 15, 20) != 0 {
		t.Error("queued refund")
	}
	c.Start, c.Status = 11, Active
	if Refund(c, 13, 20) != 1200 || Refund(c, 14, 20) != 800 {
		t.Error("active refund")
	}
	// verified on the live server: q=10, offer=18, dur=5, cancelled one tick before end -> 288
	c = Contract{Qty: 10, Offer: 18, Dur: 5, Submitted: 5, End: 10, Start: 6, Status: Active}
	if Refund(c, 9, 20) != 288 {
		t.Errorf("got %d", Refund(c, 9, 20))
	}
	// queued cancel observed live: 621 x 19 x 3 = 35397 -> 28318
	c = Contract{Qty: 621, Offer: 19, Dur: 3, Submitted: 12, End: 15, Start: -1}
	if Refund(c, 13, 20) != 28318 {
		t.Errorf("got %d", Refund(c, 13, 20))
	}
}

func TestCostAndDuration(t *testing.T) {
	if CostPerDelivered(5, false) != 1.25 || !near(CostPerDelivered(5, true), 1.1333333333333333) || !near(CostPerDelivered(20, true), 1.0222222222222221) {
		t.Error("cost per delivered")
	}
	p := DefaultParams()
	for ticks, want := range map[int]int{50: 5, 19: 1, 1800: 180, 30: 3} {
		p.PlayingTicks = ticks
		if MaxDuration(p) != want {
			t.Errorf("T=%d got %d", ticks, MaxDuration(p))
		}
	}
}

func contractWorld() *World {
	p := DefaultParams()
	p.PlayingTicks = 100
	w := NewWorld(p,
		[]Store{{ID: 0, Shelf: 35}, {ID: 1, Shelf: 1000}},
		[]Zone{{ID: 0, Pop: 200, Stores: []int{0, 1}}},
		[]Supplier{{ID: 0, Price: 18, Cap: 100}, {ID: 1, Price: 24, Cap: 100}}, 2)
	w.Stores[0].Owner, w.Stores[1].Owner = 0, 1
	w.Stores[0].Price, w.Stores[1].Price = 1000, 1000 // nothing sells
	return w
}

func TestContractTimeline(t *testing.T) {
	w := contractWorld()
	for w.Tick < 10 {
		w.Step()
	}
	id, err := w.Submit(1, 0, 1, 10, 18, 5)
	if err != nil || w.Cash[1] != 100000-900 {
		t.Fatal(err, w.Cash[1])
	}
	got := map[int]int{}
	for w.Tick < 16 {
		w.Step()
		got[w.Tick] = w.Last[1].Delivered
	}
	want := map[int]int{11: 0, 12: 10, 13: 10, 14: 10, 15: 10, 16: 0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("deliveries %v", got)
	}
	c := w.Contracts[id]
	if c.Start != 11 || c.End != 15 || c.Status != Expired || w.Suppliers[0].Used != 0 {
		t.Errorf("contract %+v used %d", c, w.Suppliers[0].Used)
	}
}

func TestDurationOneNeverDelivers(t *testing.T) {
	w := contractWorld()
	w.P.PlayingTicks = 10 // cap 1
	id, _ := w.Submit(1, 0, 1, 10, 18, 1)
	w.Step()
	w.Step()
	if w.Contracts[id].Status != Expired || w.Stores[1].Stock != 0 {
		t.Error("dur 1 must expire in the queue")
	}
	if _, err := w.Submit(1, 0, 1, 10, 18, 2); err != ErrDuration {
		t.Errorf("want ErrDuration, got %v", err)
	}
}

func TestShelfOverflowIsLost(t *testing.T) {
	w := contractWorld()
	w.Submit(0, 0, 0, 20, 18, 5)
	w.Step()
	w.Step()
	w.Step()
	if w.Stores[0].Stock != 35 || w.Last[0].Delivered != 15 || w.Last[0].Lost != 5 {
		t.Errorf("stock %d last %+v", w.Stores[0].Stock, w.Last[0])
	}
}

func TestQueuePriority(t *testing.T) {
	w := contractWorld()
	a, _ := w.Submit(0, 0, 0, 100, 18, 5)
	b, _ := w.Submit(1, 0, 1, 100, 19, 5)
	w.Step()
	if w.Contracts[a].Status != Queued || w.Contracts[b].Status != Active {
		t.Error("higher offer must activate")
	}
	// equal offers: the earlier submission activates (verified live)
	w = contractWorld()
	a, _ = w.Submit(0, 0, 0, 100, 18, 5)
	b, _ = w.Submit(1, 0, 1, 100, 18, 5)
	w.Step()
	if w.Contracts[a].Status != Active || w.Contracts[b].Status != Queued {
		t.Error("earlier equal offer must activate")
	}
	// a smaller lower offer fits when the larger does not
	w = contractWorld()
	w.Submit(1, 0, 1, 60, 18, 5)
	w.Step()
	a, _ = w.Submit(0, 0, 0, 50, 20, 5)
	b, _ = w.Submit(1, 0, 1, 40, 18, 5)
	w.Step()
	if w.Contracts[a].Status != Queued || w.Contracts[b].Status != Active || w.Suppliers[0].Used != 100 {
		t.Error("smaller lower offer should activate")
	}
	// ACTIVE contracts are never displaced; an unactivated contract expires unrefunded
	for w.Tick < w.Contracts[a].End {
		w.Step()
	}
	if w.Contracts[a].Status != Expired || w.Cash[0] != 100000-5000 {
		t.Errorf("queued expiry: %+v cash %d", w.Contracts[a], w.Cash[0])
	}
}

func TestCancelEarlyAndScore(t *testing.T) {
	w := contractWorld()
	for w.Tick < 5 {
		w.Step()
	}
	id, _ := w.Submit(1, 0, 1, 10, 18, 5)
	for w.Tick < 9 {
		w.Step()
	}
	before := w.Cash[1]
	if s := w.Score(1); s != before+30*18+288 {
		t.Errorf("score %d", s)
	}
	if err := w.Cancel(1, id); err != nil || w.Cash[1]-before != 288 || w.Stores[1].Stock != 30 || w.Suppliers[0].Used != 0 {
		t.Errorf("cancel: %v refund %d stock %d", err, w.Cash[1]-before, w.Stores[1].Stock)
	}
	if w.Cancel(1, id) != ErrNotCancellable || w.Cancel(0, id) != ErrNotOwner {
		t.Error("cancel validation")
	}
	if s := w.Score(1); s != w.Cash[1]+30*18 {
		t.Errorf("score after cancel %d", s)
	}
}

func TestSubmitValidation(t *testing.T) {
	w := contractWorld()
	if _, err := w.Submit(0, 0, 1, 10, 18, 5); err != ErrNotOwner {
		t.Error(err)
	}
	if _, err := w.Submit(0, 0, 0, 10, 17, 5); err != ErrLowOffer {
		t.Error(err)
	}
	if _, err := w.Submit(0, 0, 0, 101, 18, 5); err != ErrQty {
		t.Error(err)
	}
	if _, err := w.Submit(0, 1, 0, 100, 1000, 10); err != ErrFunds {
		t.Error(err)
	}
	if w.Cash[0] != 100000 {
		t.Error("rejected contracts must not charge")
	}
}

func TestMultiZoneSharedShelf(t *testing.T) {
	p := DefaultParams()
	w := NewWorld(p,
		[]Store{{ID: 0, Shelf: 1000}},
		[]Zone{{ID: 0, Pop: 40, Stores: []int{0}}, {ID: 1, Pop: 60, Stores: []int{0}}},
		[]Supplier{{ID: 0, Price: 20, Cap: 100}}, 1)
	w.Stores[0].Owner = 0
	w.Stores[0].Price, w.Stores[0].Stock = 30, 7 // pools 60, 90 -> willing 30, 45
	w.Step()
	if w.Last[0].Demanded != 75 || w.Last[0].Sold != 7 || w.Stores[0].Stock != 0 {
		t.Errorf("%+v", w.Last[0])
	}
	if !near(w.Stores[0].Rating, 3-(0.8-7.0/75)*0.05) {
		t.Errorf("rating %v", w.Stores[0].Rating)
	}
}

func TestDefaultMapConstants(t *testing.T) {
	sup := []Supplier{{Price: 23, Cap: 746}, {Price: 18, Cap: 593}, {Price: 22, Cap: 724}, {Price: 19, Cap: 621}, {Price: 23, Cap: 757}, {Price: 24, Cap: 793}, {Price: 24, Cap: 793}}
	w := NewWorld(DefaultParams(), nil, nil, sup, 1)
	if !near(w.R(), 65.57142857142857) || w.MinListPrice() != 18 {
		t.Errorf("R %v min %d", w.R(), w.MinListPrice())
	}
}
