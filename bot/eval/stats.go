package eval

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// PairedBootstrap returns the mean of paired differences, its 95% bootstrap interval and a
// two-sided bootstrap p-value for "mean = 0".
func PairedBootstrap(diff []float64, resamples int, seed int64) (mean, lo, hi, p float64) {
	n := len(diff)
	if n == 0 {
		return 0, 0, 0, 1
	}
	for _, d := range diff {
		mean += d
	}
	mean /= float64(n)
	allZero := true
	for _, d := range diff {
		if d != 0 {
			allZero = false
		}
	}
	if allZero {
		return 0, 0, 0, 1
	}
	rng := rand.New(rand.NewSource(seed))
	ms := make([]float64, resamples)
	below, above := 0, 0
	for i := range ms {
		s := 0.0
		for j := 0; j < n; j++ {
			s += diff[rng.Intn(n)]
		}
		ms[i] = s / float64(n)
		if ms[i] <= 0 {
			below++
		}
		if ms[i] >= 0 {
			above++
		}
	}
	sort.Float64s(ms)
	lo, hi = ms[int(0.025*float64(resamples))], ms[int(0.975*float64(resamples))-1]
	p = 2 * math.Min(float64(below), float64(above)) / float64(resamples)
	return mean, lo, hi, math.Min(1, p)
}

// BenjaminiHochberg marks which p-values survive at false-discovery rate q.
func BenjaminiHochberg(p []float64, q float64) []bool {
	m := len(p)
	idx := make([]int, m)
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return p[idx[a]] < p[idx[b]] })
	k := -1
	for r, i := range idx {
		if p[i] <= float64(r+1)/float64(m)*q {
			k = r
		}
	}
	out := make([]bool, m)
	for r := 0; r <= k; r++ {
		out[idx[r]] = true
	}
	return out
}

func zq(prob float64) float64 { return math.Sqrt2 * math.Erfinv(2*prob-1) }

// GamesForPower is the number of paired games needed to detect a mean effect with a two-sided
// test at level alpha and the given power, when the paired differences have standard deviation sd.
func GamesForPower(sd, effect, alpha, power float64) int {
	z := (zq(1-alpha/2) + zq(power)) * sd / effect
	return int(math.Ceil(z * z))
}

// Cell is one test cell (map x field x length): paired relative differences B vs A, and how many
// B games ended without a store.
type Cell struct {
	Name string
	Diff []float64
	DNQB int
}

// Verdict is the gate's decision.
type Verdict struct {
	Adopt       bool
	Reason      string
	Significant []string // cells significant after BH, with sign
}

// Decide adopts a change iff no B game ended without a store, no cell is significantly negative
// after Benjamini-Hochberg (q = 0.10), and either at least half the cells are significantly
// positive, or (neutralElsewhere) the significant cells are positive and every other cell moves
// less than 0.2% on average.
func Decide(cells []Cell, neutralElsewhere bool) Verdict {
	v := Verdict{}
	for _, c := range cells {
		if c.DNQB > 0 {
			v.Reason = "a game ended without a store in " + c.Name
			return v
		}
	}
	ps := make([]float64, len(cells))
	means := make([]float64, len(cells))
	for i, c := range cells {
		means[i], _, _, ps[i] = PairedBootstrap(c.Diff, 2000, int64(i)+1)
	}
	sig := BenjaminiHochberg(ps, 0.10)
	posN, negN, quiet := 0, 0, true
	for i, c := range cells {
		switch {
		case sig[i] && means[i] > 0:
			posN++
			v.Significant = append(v.Significant, fmt.Sprintf("+%s %+.1f%%", c.Name, 100*means[i]))
		case sig[i] && means[i] < 0:
			negN++
			v.Significant = append(v.Significant, fmt.Sprintf("-%s %+.1f%%", c.Name, 100*means[i]))
		default:
			if math.Abs(means[i]) >= 0.002 {
				quiet = false
			}
		}
	}
	switch {
	case negN > 0:
		v.Reason = fmt.Sprintf("%d cell(s) significantly worse", negN)
	case posN == 0:
		v.Reason = "no effect"
	case 2*posN >= len(cells):
		v.Adopt, v.Reason = true, fmt.Sprintf("%d of %d cells significantly better", posN, len(cells))
	case neutralElsewhere && quiet:
		v.Adopt, v.Reason = true, fmt.Sprintf("%d cell(s) better, neutral elsewhere", posN)
	default:
		v.Reason = fmt.Sprintf("only %d of %d cells better", posN, len(cells))
	}
	return v
}
