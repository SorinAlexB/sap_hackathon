// Package estimator infers what the API does not show: rival prices and game parameters.
package estimator

import (
	"spicerush/agent"
	"spicerush/twin"
)

// Rivals estimates rival selling prices from public rating changes.
//
// Our own rating change minus our (known) fulfilment term is our price term, which reveals
// the sales-weighted average price of each zone we sell in. With that average, a fully
// stocked single-zone rival's price follows directly from its own rating change.
type Rivals struct {
	Price      map[int]float64 // store id -> estimated price (>= R means "selling nothing")
	ZoneAvg    map[int]float64 // zone id -> last inferred average selling price
	prevRating map[int]float64
	prevTick   int
}

// NewRivals returns an empty estimator.
func NewRivals() *Rivals {
	return &Rivals{Price: map[int]float64{}, ZoneAvg: map[int]float64{}, prevRating: map[int]float64{}, prevTick: -1}
}

// Own describes one of our stores during the tick that just completed.
type Own struct {
	Store          int
	Price          int64
	Demanded, Sold int
}

// Update consumes the view after a tick together with what our stores did in that tick.
func (r *Rivals) Update(v agent.TickView, own []Own) {
	defer func() {
		for _, s := range v.Stores {
			r.prevRating[s.ID] = s.Rating
		}
		r.prevTick = v.Tick
	}()
	if r.prevTick != v.Tick-1 {
		return
	}
	R := v.R()
	scale := v.P.RatingDeltaScale
	if scale <= 0 {
		return
	}
	for _, o := range own {
		if o.Sold <= 0 {
			continue
		}
		st := v.Stores[o.Store]
		prev, ok := r.prevRating[o.Store]
		if !ok || st.Rating >= v.P.MaxRating || st.Rating <= v.P.MinRating {
			continue
		}
		adj := st.Rating - prev - twin.FulfillmentDelta(v.P, o.Demanded, o.Sold)
		denom := 1 - adj/scale
		if denom <= 0.05 {
			continue
		}
		avg := float64(o.Price) / denom // blended across the store's zones
		if adj > -1e-12 && adj < 1e-12 {
			// no price term: either we are the only seller or everyone charges the same
			avg = float64(o.Price)
		}
		for _, zi := range st.Zones {
			sellers := 0
			for _, j := range v.Zones[zi].Stores {
				if v.Stores[j].Owner >= 0 {
					sellers++
				}
			}
			if sellers < 2 {
				continue
			}
			r.ZoneAvg[zi] = avg
			for _, j := range v.Zones[zi].Stores {
				rv := v.Stores[j]
				if rv.Owner < 0 || rv.Owner == v.Me {
					continue
				}
				pj, ok := r.prevRating[j]
				if !ok || rv.Rating >= v.P.MaxRating || rv.Rating <= v.P.MinRating {
					continue
				}
				full := (1 - v.P.FulfillTarget) * v.P.RewardScale
				est := avg * (1 - (rv.Rating-pj-full)/scale)
				if est < 1 {
					est = 1
				}
				if est > R+1 {
					est = R + 1
				}
				if old, ok := r.Price[j]; ok {
					est = 0.5*old + 0.5*est
				}
				r.Price[j] = est
			}
		}
	}
}

// PriceOf returns the estimate for a rival store, or fallback when unknown.
func (r *Rivals) PriceOf(store int, fallback float64) float64 {
	if p, ok := r.Price[store]; ok {
		return p
	}
	return fallback
}
