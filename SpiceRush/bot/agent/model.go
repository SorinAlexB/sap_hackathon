package agent

import (
	"math"

	"spicerush/twin"
)

// Pools returns a store's demand pool in each of its zones (same order as Stores[s].Zones),
// computed from public ratings and owners exactly as the server does.
func Pools(v WorldView, s int) []int {
	st := v.Stores[s]
	out := make([]int, len(st.Zones))
	for i, zi := range st.Zones {
		var total float64
		n := 0
		for _, o := range v.Zones[zi].Stores {
			if v.Stores[o].Owner >= 0 {
				total += v.Stores[o].Rating
				n++
			}
		}
		out[i] = twin.Pool(twin.Customers(v.Zones[zi].Pop, st.Rating, total, n), v.P.DPC)
	}
	return out
}

// StaticPrice is the one-tick profit-maximising price for a local monopolist with unit cost c.
func StaticPrice(R, c float64) int64 {
	p := int64(math.Floor((R+c)/2 + 0.5))
	if p < 1 {
		p = 1
	}
	return p
}

// ParkPrice is the lowest integer price with zero willing demand: an empty shelf at this
// price costs no rating.
func ParkPrice(R float64) int64 { return int64(math.Ceil(R)) + 1 }

// BestStaticPrice searches integer prices for the highest one-tick profit given pools,
// unit cost and available stock. It also returns the units sold at that price.
func BestStaticPrice(pools []int, R, c float64, stock int) (int64, int) {
	best, bestSold := ParkPrice(R), 0
	bestProfit := math.Inf(-1)
	lo := int64(math.Floor(c)) + 1
	if lo < 1 {
		lo = 1
	}
	for p := lo; p <= int64(math.Ceil(R)); p++ {
		_, sold := twin.StoreSales(pools, p, R, stock)
		profit := (float64(p) - c) * float64(sold)
		if profit > bestProfit || (profit == bestProfit && p > best) {
			best, bestSold, bestProfit = p, sold, profit
		}
	}
	return best, bestSold
}
