// Package league is empirical game-theoretic analysis for the bot: a payoff table of strategies
// estimated by simulation, its Nash equilibrium (fictitious play), exploitability, and sampling of
// opponents from the equilibrium mix (the meta-solver of PSRO; Tuyls et al., arXiv 1803.06376).
package league

import (
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"runtime"
	"sort"
	"sync"

	"spicerush/agent"
	"spicerush/agent/twinbot"
	"spicerush/agent/zoo"
	"spicerush/sim"
	"spicerush/twin"
)

// Strategy is one pure strategy of the empirical game: a zoo opponent or the twin bot with parameters.
type Strategy struct {
	Name   string          `json:"name"`
	Kind   string          `json:"kind"` // "zoo" or "twin"
	Params *twinbot.Params `json:"params,omitempty"`
}

// Make builds an agent of this strategy.
func (s Strategy) Make(seed int64) agent.Agent {
	if s.Kind == "twin" {
		p := twinbot.DefaultParams()
		if s.Params != nil {
			p = *s.Params
		}
		return twinbot.New(s.Name, p, seed)
	}
	a, ok := zoo.ByName(s.Name, seed)
	if !ok {
		panic("unknown strategy " + s.Name)
	}
	return a
}

// Game is a saved empirical game.
type Game struct {
	Strategies     []Strategy  `json:"strategies"`
	Payoff         [][]float64 `json:"payoff"` // [i][j]: strategy i as one seat in a field of j
	Nash           []float64   `json:"nash"`
	Exploitability float64     `json:"exploitability"`
}

// Save and Load persist an empirical game.
func (g Game) Save(path string) error {
	b, err := json.MarshalIndent(g, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func Load(path string) (Game, error) {
	var g Game
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, &g)
	}
	return g, err
}

// cell plays games of strategy i as one seat against a field of strategy j and returns i's mean net
// worth divided by the field's mean net worth (1 = average, >1 = beats the field).
func cell(i, j Strategy, maps []sim.MapSpec, ticks, games int, seed int64) float64 {
	sum := 0.0
	for _, m := range maps {
		n := m.Teams
		if n <= 0 {
			n = len(m.Stores) / 3
		}
		for g := 0; g < games; g++ {
			sd := seed + int64(g)*7919
			rng := rand.New(rand.NewSource(sd))
			me := rng.Intn(n)
			ag := make([]agent.Agent, n)
			for t := range ag {
				if t == me {
					ag[t] = i.Make(sd + int64(t))
				} else {
					ag[t] = j.Make(sd + int64(t))
				}
			}
			p := twin.DefaultParams()
			p.PlayingTicks, p.RoundSeconds = ticks, 3
			r := sim.Run(sim.Config{Map: m, P: p, Seed: sd, JitterMs: 40, SliceMs: 100}, ag)
			tot := 0.0
			for _, w := range r.NetWorth {
				tot += float64(w)
			}
			avg := math.Max(1, tot/float64(n))
			sum += float64(r.NetWorth[me]) / avg
		}
	}
	return sum / float64(len(maps)*games)
}

// Payoff estimates the whole table in parallel.
func Payoff(pool []Strategy, maps []sim.MapSpec, ticks, games int, seed int64) [][]float64 {
	n := len(pool)
	out := make([][]float64, n)
	for i := range out {
		out[i] = make([]float64, n)
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i := range pool {
		for j := range pool {
			wg.Add(1)
			go func(i, j int) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				out[i][j] = cell(pool[i], pool[j], maps, ticks, games, seed)
			}(i, j)
		}
	}
	wg.Wait()
	return out
}

// Extend adds strategy s to a game: its row and column are estimated, the rest is reused.
func Extend(g Game, s Strategy, maps []sim.MapSpec, ticks, games int, seed int64) Game {
	n := len(g.Strategies)
	g.Strategies = append(append([]Strategy(nil), g.Strategies...), s)
	pay := make([][]float64, n+1)
	for i := range pay {
		pay[i] = make([]float64, n+1)
		if i < n {
			copy(pay[i], g.Payoff[i])
		}
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for k := 0; k <= n; k++ {
		for _, ij := range [][2]int{{n, k}, {k, n}} {
			if ij[0] == n && ij[1] == n && k != n {
				continue
			}
			wg.Add(1)
			go func(i, j int) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				pay[i][j] = cell(g.Strategies[i], g.Strategies[j], maps, ticks, games, seed)
			}(ij[0], ij[1])
		}
	}
	wg.Wait()
	g.Payoff = pay
	return g
}

// value is strategy i's payoff against a field drawn from mix (linear in the field's composition).
func value(pay [][]float64, i int, mix []float64) float64 {
	v := 0.0
	for j, w := range mix {
		v += w * pay[i][j]
	}
	return v
}

// Nash approximates a symmetric equilibrium of the "one seat against the field" game by fictitious
// play: every iteration adds a best response to the running average; the average converges.
func Nash(pay [][]float64, iters int) []float64 {
	n := len(pay)
	count := make([]float64, n)
	mix := make([]float64, n)
	for i := range mix {
		mix[i] = 1 / float64(n)
	}
	for it := 1; it <= iters; it++ {
		best, bv := 0, math.Inf(-1)
		for i := 0; i < n; i++ {
			if v := value(pay, i, mix); v > bv {
				best, bv = i, v
			}
		}
		count[best]++
		for i := range mix {
			mix[i] = count[i] / float64(it)
		}
	}
	return mix
}

// Exploitability is how much a best response gains over the mix itself (0 at a Nash equilibrium).
func Exploitability(pay [][]float64, mix []float64) float64 {
	avg, best := 0.0, math.Inf(-1)
	for i := range pay {
		v := value(pay, i, mix)
		avg += mix[i] * v
		best = math.Max(best, v)
	}
	return best - avg
}

// Sampler draws opponent strategies from a mixture.
type Sampler struct {
	S   []Strategy
	cdf []float64
}

// NewSampler keeps strategies with weight >= 1% and renormalises.
func NewSampler(g Game) Sampler {
	var s Sampler
	tot := 0.0
	idx := make([]int, len(g.Nash))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return g.Nash[idx[a]] > g.Nash[idx[b]] })
	for _, i := range idx {
		if g.Nash[i] >= 0.01 {
			s.S = append(s.S, g.Strategies[i])
			tot += g.Nash[i]
			s.cdf = append(s.cdf, tot)
		}
	}
	for k := range s.cdf {
		s.cdf[k] /= tot
	}
	return s
}

// Draw picks a strategy for one seat.
func (s Sampler) Draw(rng *rand.Rand) Strategy {
	u := rng.Float64()
	for k, c := range s.cdf {
		if u <= c {
			return s.S[k]
		}
	}
	return s.S[len(s.S)-1]
}
