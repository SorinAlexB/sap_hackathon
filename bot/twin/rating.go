package twin

// FulfillmentDelta is the rating change from serving sold of demanded willing units.
func FulfillmentDelta(p Params, demanded, sold int) float64 {
	if demanded <= 0 {
		return 0
	}
	f := float64(sold) / float64(demanded)
	if f >= p.FulfillTarget {
		return (f - p.FulfillTarget) * p.RewardScale
	}
	return -(p.FulfillTarget - f) * p.PenaltyScale
}

// Sale is units a store sold in one zone at a unit price during one tick.
type Sale struct {
	Zone, Store, Qty int
	Price            int64
}

// PriceDeltas returns each store's price-comparison rating change for one tick of sales.
// A zone contributes only when at least two stores sold there and its average price is non-zero.
func PriceDeltas(p Params, sales []Sale) map[int]float64 {
	type agg struct {
		units  int64
		value  float64
		first  int
		stores int
	}
	zones := map[int]*agg{}
	total := map[int]int{}
	for _, s := range sales {
		if s.Qty <= 0 {
			continue
		}
		total[s.Store] += s.Qty
		a := zones[s.Zone]
		if a == nil {
			a = &agg{first: s.Store, stores: 1}
			zones[s.Zone] = a
		} else if a.stores == 1 && s.Store != a.first {
			a.stores = 2
		}
		a.units += int64(s.Qty)
		a.value += float64(s.Price) * float64(s.Qty)
	}
	out := map[int]float64{}
	for _, s := range sales {
		if s.Qty <= 0 {
			continue
		}
		a := zones[s.Zone]
		if a.stores < 2 {
			continue
		}
		avg := a.value / float64(a.units)
		if avg == 0 {
			continue
		}
		diff := (avg - float64(s.Price)) / avg
		out[s.Store] += float64(s.Qty) / float64(total[s.Store]) * diff * p.RatingDeltaScale
	}
	return out
}

// ClampRating applies the game's floor and ceiling.
func ClampRating(p Params, r float64) float64 {
	if r > p.MaxRating {
		return p.MaxRating
	}
	if r < p.MinRating {
		return p.MinRating
	}
	return r
}
