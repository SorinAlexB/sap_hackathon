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
	"spicerush/eval"
	"spicerush/league"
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
	opt := flag.String("opt", "cmaes", "optimiser: cmaes (separable CMA-ES, common random numbers, racing) or halving")
	gens := flag.Int("generations", 25, "cmaes: generations")
	lambda := flag.Int("lambda", 12, "cmaes: candidates per generation")
	mixture := flag.String("mixture", "", "league game JSON: field \"nash\" draws opponents from its Nash mix")
	fieldList := flag.String("fields", "mixed,smart", "opponent fields used for evaluation")
	dimSet := flag.String("dims", "all", "parameters searched by cmaes: all | auction")
	flag.Parse()
	if *dimSet == "auction" {
		dims = auctionDims
	}
	if *mixture != "" {
		g, err := league.Load(*mixture)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		sp := league.NewSampler(g)
		nashSampler = &sp
	}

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
			for _, f := range strings.Split(*fieldList, ",") {
				for _, d := range []float64{1.5, 1.66} {
					combos = append(combos, combo{m, f, t, d})
				}
			}
		}
	}
	rng := rand.New(rand.NewSource(*seed))
	rng.Shuffle(len(combos), func(a, b int) { combos[a], combos[b] = combos[b], combos[a] })

	if *opt == "cmaes" {
		runCMA(combos, *gens, *lambda, *seed, *out)
		return
	}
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
		rows := arena.Play(arena.Job{Map: c.m, Field: c.field, Ticks: c.ticks, DPC: c.dpc, TellDPC: 1.5, Seed: int64(k + 1), A: cfg, Sampler: nashSampler})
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

var nashSampler *league.Sampler

// runCMA tunes with separable CMA-ES on the competition-shaped loss (bot/eval). Every candidate of a
// generation plays the same games (common random numbers); all play 8, the better half plays 16 more
// (racing). Each game's net worth is compared with the default parameters on the identical game.
func runCMA(combos []combo, gens, lambda int, seed int64, out string) {
	def := twinbot.DefaultParams()
	var mu sync.Mutex
	base := map[int]arena.Row{}
	play := func(cfg twinbot.Params, k int) arena.Row {
		c := combos[k%len(combos)]
		r, _ := arena.Candidate(arena.Play(arena.Job{Map: c.m, Field: c.field, Ticks: c.ticks, DPC: c.dpc, TellDPC: 1.5, Seed: int64(k + 1), A: cfg, Sampler: nashSampler}), "cand")
		return r
	}
	baseline := func(k int) arena.Row {
		mu.Lock()
		r, ok := base[k]
		mu.Unlock()
		if !ok {
			r = play(def, k)
			mu.Lock()
			base[k] = r
			mu.Unlock()
		}
		return r
	}
	lp := eval.DefaultLossParams()
	evalOn := func(cands []twinbot.Params, ks []int) [][]eval.Game {
		res := make([][]eval.Game, len(cands))
		for i := range res {
			res[i] = make([]eval.Game, len(ks))
		}
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i, c := range cands {
			for j, k := range ks {
				wg.Add(1)
				go func(i, j, k int, c twinbot.Params) {
					defer wg.Done()
					sem <- struct{}{}
					defer func() { <-sem }()
					r, b := play(c, k), baseline(k)
					res[i][j] = eval.Game{W: r.NetWorth, WDefault: b.NetWorth, WBestRival: r.BestRival, DNQ: r.DNQ}
				}(i, j, k, c)
			}
		}
		wg.Wait()
		return res
	}
	loss := func(g []eval.Game) float64 {
		t, _, _, _, dq := eval.Loss(g, lp)
		if dq {
			return math.Inf(1)
		}
		return t
	}
	cma := NewCMA(encode(def), 0.15, lambda, seed)
	best, bestLoss := def, 0.0 // the defaults have loss ~0 against themselves on growth; hinge/cvar decide
	fmt.Println("gen  best-of-gen-loss  sigma   (loss vs defaults: negative = better)")
	for g := 0; g < gens; g++ {
		xs := cma.Ask()
		cands := make([]twinbot.Params, len(xs))
		for i, x := range xs {
			cands[i] = decode(x)
		}
		first := make([]int, 8)
		rest := make([]int, 16)
		for i := range first {
			first[i] = g*24 + i
		}
		for i := range rest {
			rest[i] = g*24 + 8 + i
		}
		r1 := evalOn(cands, first)
		losses := make([]float64, len(cands))
		order := make([]int, len(cands))
		for i := range cands {
			losses[i] = loss(r1[i])
			order[i] = i
		}
		sort.Slice(order, func(a, b int) bool { return losses[order[a]] < losses[order[b]] })
		surv := order[:len(order)/2]
		sc := make([]twinbot.Params, len(surv))
		for i, idx := range surv {
			sc[i] = cands[idx]
		}
		r2 := evalOn(sc, rest)
		genBest, genBestLoss := -1, math.Inf(1)
		for i, idx := range surv {
			all := append(append([]eval.Game(nil), r1[idx]...), r2[i]...)
			losses[idx] = loss(all)
			if losses[idx] < genBestLoss {
				genBest, genBestLoss = idx, losses[idx]
			}
		}
		for _, idx := range order[len(order)/2:] {
			losses[idx] += 1 // eliminated in the race: rank after every survivor
		}
		// the defaults' loss on the same 24 games, for reference
		dl := loss(append(append([]eval.Game(nil), evalOn([]twinbot.Params{def}, first)[0]...), evalOn([]twinbot.Params{def}, rest)[0]...))
		rel := genBestLoss - dl
		if genBest >= 0 && rel < bestLoss {
			best, bestLoss = cands[genBest], rel
		}
		cma.Tell(xs, losses)
		fmt.Printf("%3d  %+.4f (defaults %.4f)  %.3f\n", g, rel, dl, cma.sigma)
	}
	b, _ := json.MarshalIndent(best, "", "  ")
	os.WriteFile(out, b, 0o644)
	m, _ := json.MarshalIndent(decode(cma.Mean()), "", "  ")
	os.WriteFile(strings.TrimSuffix(out, ".json")+".mean.json", m, 0o644)
	fmt.Printf("best (loss %+.4f vs defaults on its generation's games) written to %s; CMA mean to %s\n", bestLoss, out, strings.TrimSuffix(out, ".json")+".mean.json")
}
