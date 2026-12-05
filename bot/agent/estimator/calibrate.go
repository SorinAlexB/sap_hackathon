package estimator

import (
	"math"
	"regexp"
	"strconv"

	"spicerush/twin"
)

// Obs is one store-tick of our own sales. When sales were not limited by stock, units sold equal
// willing demand exactly: sold = sum over zones round(round(customers*DPC) * (1 - price/(K*avg))).
// When the shelf sold out (AtLeast) it only bounds willing demand from below.
type Obs struct {
	Customers []int // per served zone, from public ratings before the tick
	Price     int64
	Sold      int
	AvgList   float64
	AtLeast   bool // the shelf sold out: willing demand was at least Sold
}

// Calib is the current belief about the demand parameters.
type Calib struct {
	DPC, K    float64
	Confident bool
	Obs       int
}

// Calibrator recovers demandPerCustomer and demandElasticityK from our own sales.
// Each observation is an exact integer equation, so a grid search with a mismatch count
// identifies the parameters after a few ticks. Ties break toward the announced prior.
type Calibrator struct {
	PriorDPC, PriorK float64
	obs              []Obs
	dpcs, ks         []float64
	miss             [][]int
}

// NewCalibrator builds the search grid around the announced or default values.
func NewCalibrator(priorDPC, priorK float64) *Calibrator {
	c := &Calibrator{PriorDPC: priorDPC, PriorK: priorK}
	for d := 1.0; d <= 3.0001; d += 0.01 {
		c.dpcs = append(c.dpcs, math.Round(d*100)/100)
	}
	for k := 1.5; k <= 6.0001; k += 0.25 {
		c.ks = append(c.ks, k)
	}
	c.addUnique(&c.dpcs, priorDPC)
	c.addUnique(&c.ks, priorK)
	c.miss = make([][]int, len(c.dpcs))
	for i := range c.miss {
		c.miss[i] = make([]int, len(c.ks))
	}
	return c
}

func (c *Calibrator) addUnique(xs *[]float64, v float64) {
	for _, x := range *xs {
		if math.Abs(x-v) < 1e-9 {
			return
		}
	}
	*xs = append(*xs, v)
}

func predict(o Obs, dpc, k float64) int {
	R := k * o.AvgList
	n := 0
	for _, cu := range o.Customers {
		n += twin.Willing(twin.Pool(cu, dpc), o.Price, R)
	}
	return n
}

// Add records an observation and updates the mismatch table.
func (c *Calibrator) Add(o Obs) {
	if o.Sold <= 0 {
		return // zero sales carry little information (price may be above R)
	}
	c.obs = append(c.obs, o)
	for i, d := range c.dpcs {
		for j, k := range c.ks {
			pr := predict(o, d, k)
			if pr != o.Sold && !(o.AtLeast && pr > o.Sold) {
				c.miss[i][j]++
			}
		}
	}
}

// Best returns the best-fitting parameters. Confident means at least 3 observations and a
// unique cell (among those within 0.02 of each other in DPC) with zero mismatches.
func (c *Calibrator) Best() Calib {
	out := Calib{DPC: c.PriorDPC, K: c.PriorK, Obs: len(c.obs)}
	if len(c.obs) == 0 {
		return out
	}
	bestMiss, bestDist := math.MaxInt32, math.Inf(1)
	zero := 0
	for i, d := range c.dpcs {
		for j, k := range c.ks {
			m := c.miss[i][j]
			if m == 0 {
				zero++
			}
			dist := math.Abs(d-c.PriorDPC)/c.PriorDPC + math.Abs(k-c.PriorK)/c.PriorK
			if m < bestMiss || (m == bestMiss && dist < bestDist) {
				bestMiss, bestDist = m, dist
				out.DPC, out.K = d, k
			}
		}
	}
	// a single observation tolerates neighbouring grid values; demand a clean, small set
	out.Confident = len(c.obs) >= 3 && bestMiss == 0 && zero <= 3
	if bestMiss > len(c.obs)/3 {
		// the model does not fit (e.g. our sold count is wrong); fall back to the prior
		out.DPC, out.K, out.Confident = c.PriorDPC, c.PriorK, false
	}
	return out
}

var limitRe = regexp.MustCompile(`limit of (\d+) ticks`)

// ParseDurationLimit extracts N from the server error "Contract duration must not exceed the
// limit of N ticks". Probing with an over-long contract costs nothing and reveals the cap.
func ParseDurationLimit(msg string) (int, bool) {
	m := limitRe.FindStringSubmatch(msg)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}
