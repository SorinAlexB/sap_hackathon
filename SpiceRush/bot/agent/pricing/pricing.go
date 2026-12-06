// Package pricing chooses selling prices by rolling the twin's zone model forward.
package pricing

import (
	"math"

	"spicerush/agent"
	"spicerush/twin"
)

// Params tune the price policy.
type Params struct {
	Horizon     int     // rollout length cap in ticks (0 = to the end of the game)
	Every       int     // re-optimise every N ticks (>=1)
	RivalWeight float64 // 0 = ignore ratings (static profit price), 1 = full rollout value
	MinMargin   float64 // never price below unitCost*(1+MinMargin)
	Step        int64   // coarse candidate step before refinement
}

// DefaultParams are the starting values before tuning.
func DefaultParams() Params {
	return Params{Horizon: 400, Every: 3, RivalWeight: 1, MinMargin: 0.05, Step: 3}
}

// Policy holds per-store cached decisions.
type Policy struct {
	P    Params
	last map[int]cached
}

type cached struct {
	tick  int
	price int64
}

// New returns a price policy.
func New(p Params) *Policy {
	if p.Every < 1 {
		p.Every = 1
	}
	if p.Step < 1 {
		p.Step = 1
	}
	return &Policy{P: p, last: map[int]cached{}}
}

// rival is another owned store in one of our zones.
type rival struct {
	rating float64
	price  float64
	zones  []int // indices into the local zone list it shares with us
}

// local is the neighbourhood of one of our stores.
type local struct {
	p      twin.Params
	R      float64
	pops   []int
	rating float64
	rivals []rival
	inZone [][]int // per local zone: rival indices
}

func buildLocal(v agent.TickView, store int, rivalPrice func(int) float64) *local {
	st := v.Stores[store]
	l := &local{p: v.P, R: v.R(), rating: st.Rating}
	idx := map[int]int{}
	for zi, z := range st.Zones {
		l.pops = append(l.pops, v.Zones[z].Pop)
		l.inZone = append(l.inZone, nil)
		for _, j := range v.Zones[z].Stores {
			o := v.Stores[j]
			if j == store || o.Owner < 0 {
				continue
			}
			ri, ok := idx[j]
			if !ok {
				ri = len(l.rivals)
				idx[j] = ri
				l.rivals = append(l.rivals, rival{rating: o.Rating, price: rivalPrice(j)})
			}
			l.rivals[ri].zones = append(l.rivals[ri].zones, zi)
			l.inZone[zi] = append(l.inZone[zi], ri)
		}
	}
	return l
}

// rollout returns total profit of holding price p for h ticks. firstStock caps the first
// tick's sales (-1 = unconstrained); later ticks assume supply follows demand.
func (l *local) rollout(p int64, c float64, h int, firstStock int) float64 {
	nz := len(l.pops)
	rating := l.rating
	rr := make([]float64, len(l.rivals))
	for i := range l.rivals {
		rr[i] = l.rivals[i].rating
	}
	radj := make([]float64, len(l.rivals))
	rsold := make([]float64, len(l.rivals))
	sold := make([]float64, nz)
	frac := twin.Fraction(p, l.R)
	full := (1 - l.p.FulfillTarget) * l.p.RewardScale
	total := 0.0
	for t := 0; t < h; t++ {
		for i := range radj {
			radj[i], rsold[i] = 0, 0
		}
		var mySold, myAdj float64
		for z := 0; z < nz; z++ {
			sum := rating
			for _, ri := range l.inZone[z] {
				sum += rr[ri]
			}
			pop := float64(l.pops[z]) * l.p.DPC
			mine := pop * rating / sum * frac
			sold[z] = mine
			mySold += mine
		}
		scaleFirst := 1.0
		if t == 0 && firstStock >= 0 && mySold > float64(firstStock) {
			scaleFirst = float64(firstStock) / mySold
		}
		demanded := mySold
		mySold *= scaleFirst
		for z := 0; z < nz; z++ {
			sum := rating
			for _, ri := range l.inZone[z] {
				sum += rr[ri]
			}
			pop := float64(l.pops[z]) * l.p.DPC
			mine := sold[z] * scaleFirst
			units, value := mine, mine*float64(p)
			sellers := 0
			if mine > 0 {
				sellers++
			}
			for _, ri := range l.inZone[z] {
				q := pop * rr[ri] / sum * math.Max(0, 1-l.rivals[ri].price/l.R)
				if q > 0 {
					sellers++
					units += q
					value += q * l.rivals[ri].price
				}
			}
			if sellers < 2 || units <= 0 {
				continue
			}
			avg := value / units
			if avg <= 0 {
				continue
			}
			if mySold > 0 {
				myAdj += mine / mySold * (avg - float64(p)) / avg * l.p.RatingDeltaScale
			}
			for _, ri := range l.inZone[z] {
				q := pop * rr[ri] / sum * math.Max(0, 1-l.rivals[ri].price/l.R)
				if q > 0 {
					// weight by this zone's share of the rival's zones we can see
					radj[ri] += (avg - l.rivals[ri].price) / avg * l.p.RatingDeltaScale / float64(len(l.rivals[ri].zones))
					rsold[ri] += q
				}
			}
		}
		total += (float64(p) - c) * mySold
		f := full
		if demanded > 0 && mySold < demanded {
			f = twin.FulfillmentDelta(l.p, 1000, int(1000*mySold/demanded))
		} else if demanded <= 0 {
			f = 0
		}
		rating = twin.ClampRating(l.p, rating+f+myAdj)
		for i := range rr {
			rf := full
			if rsold[i] <= 0 {
				rf = 0
			}
			rr[i] = twin.ClampRating(l.p, rr[i]+rf+radj[i])
		}
	}
	return total
}

// Price returns the selling price for one store this tick.
//
//	unitCost    replacement cost per unit
//	stockAtShop units that will be on the shelf at the next shopping step
//	rivalPrice  estimated price of a rival store
func (pl *Policy) Price(v agent.TickView, store int, unitCost float64, stockAtShop int, rivalPrice func(int) float64) int64 {
	R := v.R()
	park := agent.ParkPrice(R)
	if stockAtShop <= 0 {
		return park
	}
	ticksLeft := v.P.PlayingTicks - v.Tick
	if ticksLeft <= 1 {
		unitCost = math.Min(unitCost, float64(v.MinListPrice())) // salvage value on the last tick
	}
	pools := agent.Pools(v.WorldView, store)
	static, _ := agent.BestStaticPrice(pools, R, unitCost, 1<<30)
	target := static
	if pl.P.RivalWeight > 0 && ticksLeft > 2 {
		c, ok := pl.last[store]
		if ok && v.Tick-c.tick < pl.P.Every && v.Tick >= c.tick {
			target = c.price
		} else {
			target = pl.optimise(v, store, unitCost, static, rivalPrice, ticksLeft)
			pl.last[store] = cached{v.Tick, target}
		}
	}
	// never sell out below the price that clears the shelf: raise until willing <= stock
	p := target
	for p < park {
		if w, _ := twin.StoreSales(pools, p, R, stockAtShop); w <= stockAtShop {
			break
		}
		p++
	}
	return p
}

func (pl *Policy) optimise(v agent.TickView, store int, c float64, static int64, rivalPrice func(int) float64, ticksLeft int) int64 {
	l := buildLocal(v, store, rivalPrice)
	if len(l.rivals) == 0 {
		return static
	}
	h := ticksLeft
	if pl.P.Horizon > 0 && h > pl.P.Horizon {
		h = pl.P.Horizon
	}
	lo := int64(math.Ceil(c * (1 + pl.P.MinMargin)))
	if lo < 1 {
		lo = 1
	}
	hi := int64(math.Ceil(l.R)) - 1
	if lo > hi {
		return static
	}
	best, bestV := static, math.Inf(-1)
	eval := func(p int64) {
		if p < lo || p > hi {
			return
		}
		val := l.rollout(p, c, h, -1)
		if val > bestV || (val == bestV && p > best) {
			best, bestV = p, val
		}
	}
	for p := lo; p <= hi; p += pl.P.Step {
		eval(p)
	}
	eval(static)
	center := best
	for p := center - pl.P.Step + 1; p < center+pl.P.Step; p++ {
		if p != center {
			eval(p)
		}
	}
	if pl.P.RivalWeight < 1 {
		best = int64(math.Floor(pl.P.RivalWeight*float64(best) + (1-pl.P.RivalWeight)*float64(static) + 0.5))
	}
	return best
}
