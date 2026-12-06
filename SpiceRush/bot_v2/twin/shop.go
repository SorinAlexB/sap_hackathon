package twin

import "math"

// rnd is Java's Math.round for the non-negative values used by the server.
func rnd(x float64) int { return int(math.Floor(x + 0.5)) }

// Customers is a store's share of a zone's population, by rating.
func Customers(pop int, rating, sumOwnedRatings float64, nOwned int) int {
	if sumOwnedRatings > 0 {
		return rnd(float64(pop) * rating / sumOwnedRatings)
	}
	if nOwned <= 0 {
		return 0
	}
	return pop / nOwned
}

// Pool is the maximum demand of a group of customers.
func Pool(customers int, dpc float64) int { return rnd(float64(customers) * dpc) }

// Reservation is the price at which demand reaches zero.
func Reservation(p Params, avgListPrice float64) float64 { return p.K * avgListPrice }

// Fraction is the share of the pool willing to buy at price. R <= 0 means inelastic demand.
func Fraction(price int64, R float64) float64 {
	if R <= 0 {
		return 1
	}
	return math.Max(0, 1-float64(price)/R)
}

// Willing is the willing demand of a pool at a price.
func Willing(pool int, price int64, R float64) int { return rnd(float64(pool) * Fraction(price, R)) }

// AllocateStock splits stock across zone demands proportionally in whole units;
// leftover units go to the largest remainders, ties to the lower index.
func AllocateStock(stock int, demand []int) []int {
	out := make([]int, len(demand))
	allocateInto(stock, demand, out, make([]int64, len(demand)))
	return out
}

func allocateInto(stock int, demand, out []int, rem []int64) {
	var total int64
	for i, d := range demand {
		total += int64(d)
		out[i] = 0
	}
	if total == 0 || stock <= 0 {
		return
	}
	avail := int64(stock)
	if total < avail {
		avail = total
	}
	left := avail
	for i, d := range demand {
		num := avail * int64(d)
		out[i] = int(num / total)
		left -= int64(out[i])
		rem[i] = num % total
	}
	for ; left > 0; left-- {
		best := -1
		for i := range demand {
			if rem[i] >= 0 && (best < 0 || rem[i] > rem[best]) {
				best = i
			}
		}
		out[best]++
		rem[best] = -1
	}
}

// StoreSales predicts one store's tick: willing demand per zone pool and units sold from stock.
func StoreSales(pools []int, price int64, R float64, stock int) (willing, sold int) {
	if len(pools) == 1 {
		willing = Willing(pools[0], price, R)
	} else {
		for _, pl := range pools {
			willing += Willing(pl, price, R)
		}
	}
	sold = willing
	if stock < sold {
		sold = stock
	}
	if sold < 0 {
		sold = 0
	}
	return
}
