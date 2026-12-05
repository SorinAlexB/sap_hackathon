package twin

import (
	"errors"
	"sort"
)

// Store, Zone and Supplier use dense indices as IDs inside the twin.
type Store struct {
	ID     int
	Name   string
	Shelf  int
	Owner  int // team index, -1 = unowned
	Rating float64
	Stock  int
	Price  int64 // 0 = never set (sells for free)
	Zones  []int // ascending zone id
}

type Zone struct {
	ID     int
	Name   string
	Pop    int
	Stores []int
}

type Supplier struct {
	ID    int
	Name  string
	Price int64
	Cap   int
	Used  int
}

// StoreTick is what happened to one owned store in the last Step.
type StoreTick struct {
	Demanded, Sold int
	Revenue        int64
	Delivered      int
	Lost           int // delivered units discarded for lack of shelf space
}

// World is the full game state during PLAYING.
type World struct {
	P         Params
	Tick      int
	Stores    []Store
	Zones     []Zone
	Suppliers []Supplier
	Contracts []Contract
	Cash      []int64
	Revenue   []int64
	Last      []StoreTick // per store, last Step

	live      []int // indices of QUEUED/ACTIVE contracts
	submitted []int // contracts ever submitted, per team
	avgList   float64
	minList   int64
	sales     []Sale
	pools     [][]int // per store, per served zone
}

// NewWorld wires a world for n teams. Stores start unowned at the initial rating.
func NewWorld(p Params, stores []Store, zones []Zone, suppliers []Supplier, teams int) *World {
	w := &World{P: p, Stores: stores, Zones: zones, Suppliers: suppliers}
	w.Cash = make([]int64, teams)
	w.Revenue = make([]int64, teams)
	w.submitted = make([]int, teams)
	for i := range w.Cash {
		w.Cash[i] = p.StartingBalance
	}
	for i := range w.Stores {
		w.Stores[i].Zones = w.Stores[i].Zones[:0]
	}
	for zi := range w.Zones {
		for _, s := range w.Zones[zi].Stores {
			w.Stores[s].Zones = append(w.Stores[s].Zones, zi)
		}
	}
	for i := range w.Stores {
		sort.Ints(w.Stores[i].Zones)
		if w.Stores[i].Rating == 0 {
			w.Stores[i].Rating = p.InitialRating
		}
	}
	w.Last = make([]StoreTick, len(stores))
	w.pools = make([][]int, len(stores))
	w.refreshSuppliers()
	return w
}

func (w *World) refreshSuppliers() {
	var sum float64
	w.minList = 0
	for i, s := range w.Suppliers {
		sum += float64(s.Price)
		if i == 0 || s.Price < w.minList {
			w.minList = s.Price
		}
	}
	if len(w.Suppliers) > 0 {
		w.avgList = sum / float64(len(w.Suppliers))
	}
}

// AvgListPrice is the average listed supplier price (the demand model's wholesale cost).
func (w *World) AvgListPrice() float64 { return w.avgList }

// MinListPrice is the cheapest listed supplier price (the inventory valuation).
func (w *World) MinListPrice() int64 { return w.minList }

// R is the reservation price.
func (w *World) R() float64 { return Reservation(w.P, w.avgList) }

var (
	ErrNotOwner       = errors.New("team does not own store")
	ErrBadContract    = errors.New("price, quantity and duration must be positive")
	ErrLowOffer       = errors.New("offeredPrice below the supplier's listed price")
	ErrQty            = errors.New("quantity exceeds supplier capacity")
	ErrDuration       = errors.New("contract duration exceeds the limit")
	ErrLimit          = errors.New("contract budget exhausted")
	ErrFunds          = errors.New("insufficient balance")
	ErrNotCancellable = errors.New("contract already cancelled or expired")
)

// Submit validates and stores a contract exactly as ContractService.submitContract does.
func (w *World) Submit(team, supplier, store, qty int, offer int64, dur int) (int, error) {
	if store < 0 || store >= len(w.Stores) || w.Stores[store].Owner != team {
		return -1, ErrNotOwner
	}
	if offer <= 0 || qty <= 0 || dur <= 0 {
		return -1, ErrBadContract
	}
	sup := &w.Suppliers[supplier]
	if offer < sup.Price {
		return -1, ErrLowOffer
	}
	if qty > sup.Cap {
		return -1, ErrQty
	}
	if dur > MaxDuration(w.P) {
		return -1, ErrDuration
	}
	cost := offer * int64(qty) * int64(dur)
	if w.submitted[team] >= w.P.MaxContracts {
		return -1, ErrLimit
	}
	n := 0
	for _, ci := range w.live {
		if w.Contracts[ci].Team == team {
			n++
		}
	}
	if n >= w.P.MaxLiveContracts {
		return -1, ErrLimit
	}
	if w.Cash[team] < cost {
		return -1, ErrFunds
	}
	w.Cash[team] -= cost
	w.submitted[team]++
	id := len(w.Contracts)
	w.Contracts = append(w.Contracts, Contract{ID: id, Team: team, Supplier: supplier, Store: store, Qty: qty,
		Offer: offer, Dur: dur, Submitted: w.Tick, End: w.Tick + dur, Start: -1, Status: Queued})
	w.live = append(w.live, id)
	return id, nil
}

// Cancel refunds a QUEUED/ACTIVE contract with the penalty and frees ACTIVE capacity.
func (w *World) Cancel(team, id int) error {
	if id < 0 || id >= len(w.Contracts) {
		return ErrNotCancellable
	}
	c := &w.Contracts[id]
	if c.Team != team {
		return ErrNotOwner
	}
	if c.Status != Queued && c.Status != Active {
		return ErrNotCancellable
	}
	w.Cash[team] += Refund(*c, w.Tick, w.P.CancelPenaltyPct)
	if c.Start >= 0 {
		w.Suppliers[c.Supplier].Used -= c.Qty
	}
	c.Status = Cancelled
	return nil
}

// SetPrice sets a store's selling price (price >= 1).
func (w *World) SetPrice(team, store int, price int64) error {
	if store < 0 || store >= len(w.Stores) || w.Stores[store].Owner != team {
		return ErrNotOwner
	}
	if price < 1 {
		return ErrBadContract
	}
	w.Stores[store].Price = price
	return nil
}

// LiveContracts returns the QUEUED/ACTIVE contracts of a team (copy).
func (w *World) LiveContracts(team int) []Contract {
	var out []Contract
	for _, ci := range w.live {
		c := w.Contracts[ci]
		if c.Team == team && (c.Status == Queued || c.Status == Active) {
			out = append(out, c)
		}
	}
	return out
}

// Step advances one tick in server order: deliver, queue expiry/activation, active expiry, shop, re-rate.
func (w *World) Step() {
	w.Tick++
	tick := w.Tick
	for i := range w.Last {
		w.Last[i] = StoreTick{}
	}
	// compact the live list (drops cancelled/expired)
	k := 0
	for _, ci := range w.live {
		if s := w.Contracts[ci].Status; s == Queued || s == Active {
			w.live[k] = ci
			k++
		}
	}
	w.live = w.live[:k]

	// 1. deliveries from contracts ACTIVE at the start of the tick
	for _, ci := range w.live {
		c := &w.Contracts[ci]
		if c.Status != Active {
			continue
		}
		st := &w.Stores[c.Store]
		n := c.Qty
		if free := st.Shelf - st.Stock; n > free {
			n = free
		}
		if n < 0 {
			n = 0
		}
		st.Stock += n
		w.Last[c.Store].Delivered += n
		w.Last[c.Store].Lost += c.Qty - n
	}
	// 2. queued: expire overdue, then activate by offer desc (stable in submission order)
	var queued []int
	for _, ci := range w.live {
		c := &w.Contracts[ci]
		if c.Status != Queued {
			continue
		}
		if tick >= c.End {
			c.Status = Expired
			continue
		}
		queued = append(queued, ci)
	}
	if len(queued) > 0 {
		sort.SliceStable(queued, func(a, b int) bool {
			return w.Contracts[queued[a]].Offer > w.Contracts[queued[b]].Offer
		})
		for _, ci := range queued {
			c := &w.Contracts[ci]
			sup := &w.Suppliers[c.Supplier]
			if sup.Cap-sup.Used >= c.Qty {
				c.Status = Active
				c.Start = tick
				sup.Used += c.Qty
			}
		}
	}
	// 3. expire ACTIVE contracts that reached their end. A contract activated this tick
	// always has tick < End, so it cannot expire in the same tick (as on the server).
	for _, ci := range w.live {
		c := &w.Contracts[ci]
		if c.Status == Active && tick >= c.End {
			c.Status = Expired
			w.Suppliers[c.Supplier].Used -= c.Qty
		}
	}
	// 4-5. shopping and ratings
	w.shop()
}

func (w *World) shop() {
	R := w.R()
	if w.avgList <= 0 || w.P.K <= 0 {
		R = 0
	}
	for i := range w.pools {
		w.pools[i] = w.pools[i][:0]
	}
	// zone pass: customers and pools per owned store, in ascending zone order
	for zi := range w.Zones {
		z := &w.Zones[zi]
		var total float64
		n := 0
		for _, s := range z.Stores {
			if w.Stores[s].Owner >= 0 {
				total += w.Stores[s].Rating
				n++
			}
		}
		if n == 0 {
			continue
		}
		for _, s := range z.Stores {
			st := &w.Stores[s]
			if st.Owner < 0 {
				continue
			}
			w.pools[s] = append(w.pools[s], Pool(Customers(z.Pop, st.Rating, total, n), w.P.DPC))
		}
	}
	w.sales = w.sales[:0]
	var willing, alloc [8]int
	var rem [8]int64
	for s := range w.Stores {
		st := &w.Stores[s]
		if st.Owner < 0 || len(w.pools[s]) == 0 {
			continue
		}
		pools := w.pools[s]
		nz := len(pools)
		wl, al, rm := willing[:0], alloc[:0], rem[:0]
		if nz > 8 {
			wl, al, rm = make([]int, 0, nz), make([]int, 0, nz), make([]int64, 0, nz)
		}
		wl, al, rm = wl[:nz], al[:nz], rm[:nz]
		frac := Fraction(st.Price, R)
		demanded := 0
		for i, pl := range pools {
			wl[i] = rnd(float64(pl) * frac)
			demanded += wl[i]
		}
		allocateInto(st.Stock, wl, al, rm)
		sold := 0
		for i, take := range al {
			if take == 0 {
				continue
			}
			sold += take
			w.sales = append(w.sales, Sale{Zone: st.Zones[i], Store: s, Qty: take, Price: st.Price})
		}
		st.Stock -= sold
		rev := st.Price * int64(sold)
		w.Cash[st.Owner] += rev
		w.Revenue[st.Owner] += rev
		lt := &w.Last[s]
		lt.Demanded, lt.Sold, lt.Revenue = demanded, sold, rev
	}
	deltas := w.priceDeltas()
	for s := range w.Stores {
		st := &w.Stores[s]
		if st.Owner < 0 || len(w.pools[s]) == 0 {
			continue
		}
		d := FulfillmentDelta(w.P, w.Last[s].Demanded, w.Last[s].Sold) + deltas[s]
		st.Rating = ClampRating(w.P, st.Rating+d)
	}
}

// priceDeltas is the slice-based equivalent of PriceDeltas over w.sales.
func (w *World) priceDeltas() []float64 {
	out := make([]float64, len(w.Stores))
	nz := len(w.Zones)
	units := make([]int64, nz)
	value := make([]float64, nz)
	first := make([]int, nz)
	multi := make([]bool, nz)
	for i := range first {
		first[i] = -1
	}
	for _, s := range w.sales {
		if first[s.Zone] < 0 {
			first[s.Zone] = s.Store
		} else if first[s.Zone] != s.Store {
			multi[s.Zone] = true
		}
		units[s.Zone] += int64(s.Qty)
		value[s.Zone] += float64(s.Price) * float64(s.Qty)
	}
	for _, s := range w.sales {
		if !multi[s.Zone] {
			continue
		}
		avg := value[s.Zone] / float64(units[s.Zone])
		if avg == 0 {
			continue
		}
		diff := (avg - float64(s.Price)) / avg
		out[s.Store] += float64(s.Qty) / float64(w.Last[s.Store].Sold) * diff * w.P.RatingDeltaScale
	}
	return out
}

// Score is a team's net worth: cash + shelf stock at the cheapest list price + live contract refunds.
func (w *World) Score(team int) int64 {
	score := w.Cash[team]
	for i := range w.Stores {
		if w.Stores[i].Owner == team {
			score += int64(w.Stores[i].Stock) * w.minList
		}
	}
	for _, ci := range w.live {
		c := w.Contracts[ci]
		if c.Team == team && (c.Status == Queued || c.Status == Active) {
			score += Refund(c, w.Tick, w.P.CancelPenaltyPct)
		}
	}
	return score
}
