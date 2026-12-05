// Command tune searches twinbot.Params by random search plus successive halving.
//
//	go run ./cmd/tune --maps ../maps --configs 64 --games 24 --rounds 3 --out params.best.json
//
// Every configuration plays the same games (paired seeds, maps, tick counts, fields). After each round
// the best quarter survives and the number of games doubles. A configuration that ever finishes a game
// without a store is disqualified. Score = mean over games of log(net worth / net worth of the default
// parameters in the identical game): a paired relative gain that weighs 50- and 1800-tick games alike.
// (Scoring against the best rival instead rewarded starving rivals on the drought map, not earning more.)
// The default parameters are configuration 0 and score exactly 0; anything selected must beat them.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"spicerush/agent/twinbot"
	"spicerush/arena"
	"spicerush/sim"
)

func sample(rng *rand.Rand) twinbot.Params {
	p := twinbot.DefaultParams()
	u := func(lo, hi float64) float64 { return lo + rng.Float64()*(hi-lo) }
	pick := func(xs ...int) int { return xs[rng.Intn(len(xs))] }
	p.Auction.Aggr = u(0.5, 4.0)
	p.Auction.PriorCover = u(0, 0.3)
	p.Auction.CoverQ = u(0.5, 1.0)
	p.Auction.MaxFrac = u(0.5, 1.0)
	p.Auction.DNQMargin = pick(1, 2, 3, 4)
	p.Auction.ReserveTicks = u(3, 15)
	p.Auction.CostDur = pick(5, 8, 12, 20)
	p.Auction.MCSamples = pick(24, 48)
	p.Pricing.Horizon = pick(100, 200, 400, 800)
	p.Pricing.Every = pick(1, 2, 3, 5)
	p.Pricing.RivalWeight = u(0, 1)
	p.Pricing.MinMargin = u(0, 0.1)
	p.Pricing.Step = int64(pick(1, 2, 3, 4))
	p.Supply.BufferTicks = u(0.3, 2)
	p.Supply.DurCap = pick(5, 8, 12, 20, 40)
	p.Supply.MinDur = pick(2, 3, 4, 5)
	p.Supply.ReserveFrac = u(0, 0.2)
	p.Supply.Overbid = u(0, 1)
	return p
}

type combo struct {
	m     sim.MapSpec
	field string
	ticks int
	dpc   float64
}

func main() {
	maps := flag.String("maps", "", "map directory (tools/mapgen.py --all)")
	names := flag.String("only", "competition,default,famine,glut,spread,tinyshelves", "maps used for evaluation")
	ticks := flag.String("ticks", "500", "tick counts used for evaluation (the competition uses 500)")
	nCfg := flag.Int("configs", 64, "initial random configurations")
	games := flag.Int("games", 24, "games per configuration in round 1 (doubles each round)")
	rounds := flag.Int("rounds", 3, "halving rounds")
	seed := flag.Int64("seed", 1, "random seed")
	out := flag.String("out", "params.best.json", "best parameters")
	flag.Parse()

	var maplist []sim.MapSpec
	for _, n := range strings.Split(*names, ",") {
		m, err := sim.LoadMap(filepath.Join(*maps, n+".json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		maplist = append(maplist, m)
	}
	var combos []combo
	for _, m := range maplist {
		for _, ts := range strings.Split(*ticks, ",") {
			var t int
			fmt.Sscan(ts, &t)
			for _, f := range []string{"mixed", "smart"} {
				for _, d := range []float64{1.5, 1.66} {
					combos = append(combos, combo{m, f, t, d})
				}
			}
		}
	}
	rng := rand.New(rand.NewSource(*seed))
	rng.Shuffle(len(combos), func(a, b int) { combos[a], combos[b] = combos[b], combos[a] })

	cfgs := []twinbot.Params{twinbot.DefaultParams()}
	for len(cfgs) < *nCfg {
		cfgs = append(cfgs, sample(rng))
	}
	type stat struct {
		sumLog float64
		n, dnq int
		wins   int
	}
	// net worth of the default parameters in game k, computed once per game and shared
	var baseMu sync.Mutex
	base := map[int]int64{}
	play := func(cfg twinbot.Params, k int) arena.Row {
		c := combos[k%len(combos)]
		rows := arena.Play(arena.Job{Map: c.m, Field: c.field, Ticks: c.ticks, DPC: c.dpc, TellDPC: 1.5, Seed: int64(k + 1), A: cfg})
		r, _ := arena.Candidate(rows, "cand")
		return r
	}
	baseline := func(k int) int64 {
		baseMu.Lock()
		w, ok := base[k]
		baseMu.Unlock()
		if ok {
			return w
		}
		w = play(cfgs[0], k).NetWorth
		baseMu.Lock()
		base[k] = w
		baseMu.Unlock()
		return w
	}
	g := *games
	alive := make([]int, len(cfgs))
	for i := range alive {
		alive[i] = i
	}
	stats := make([]stat, len(cfgs))
	done := make([]int, len(cfgs)) // games already played per config
	for round := 1; round <= *rounds; round++ {
		var wg sync.WaitGroup
		var mu sync.Mutex
		sem := make(chan struct{}, runtime.NumCPU())
		for _, ci := range alive {
			for k := done[ci]; k < g; k++ {
				wg.Add(1)
				go func(ci, k int) {
					defer wg.Done()
					sem <- struct{}{}
					defer func() { <-sem }()
					r := play(cfgs[ci], k)
					b := baseline(k)
					mu.Lock()
					s := &stats[ci]
					s.n++
					s.sumLog += math.Log(math.Max(1, float64(r.NetWorth)) / math.Max(1, float64(b)))
					if r.DNQ {
						s.dnq++
					}
					if r.Rank == 1 {
						s.wins++
					}
					mu.Unlock()
				}(ci, k)
			}
			done[ci] = g
		}
		wg.Wait()
		score := func(ci int) float64 {
			if stats[ci].dnq > 0 {
				return math.Inf(-1)
			}
			return stats[ci].sumLog / float64(stats[ci].n)
		}
		sort.SliceStable(alive, func(a, b int) bool { return score(alive[a]) > score(alive[b]) })
		fmt.Printf("round %d: %d configs x %d games\n", round, len(alive), g)
		for r, ci := range alive {
			if r >= 5 {
				break
			}
			fmt.Printf("  #%d cfg %-3d score %+.3f (%+.1f%% net worth vs defaults) wins %d/%d dnq %d\n", r+1, ci, score(ci), 100*(math.Exp(score(ci))-1), stats[ci].wins, stats[ci].n, stats[ci].dnq)
		}
		for _, ci := range alive {
			if ci == 0 {
				fmt.Printf("  defaults: cfg 0 score %+.3f wins %d/%d dnq %d\n", score(0), stats[0].wins, stats[0].n, stats[0].dnq)
			}
		}
		keep := (len(alive) + 3) / 4
		if keep < 2 {
			keep = 2
		}
		if keep < len(alive) && round < *rounds {
			alive = alive[:keep]
		}
		g *= 2
	}
	best := cfgs[alive[0]]
	b, _ := json.MarshalIndent(best, "", "  ")
	os.WriteFile(*out, b, 0o644)
	fmt.Println("best configuration:", alive[0], "written to", *out)
}
