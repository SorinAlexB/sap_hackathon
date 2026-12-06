// Command sim runs paired A/B tournaments in-process on the twin world (no server needed).
//
// Every game is played twice with the same seed, map, auction order and opponents: once with bot A
// in the test seat, once with bot B. The paired difference removes most of the luck.
//
//	go run ./cmd/sim -maps practice-base,practice-fixed -games 8 -a v4 -b v32
//	go run ./cmd/sim -a v4 -aj '{"Auction":{"ShotFloor":0}}' -b v4      # one feature off vs on
//
// Agents: v4 (twinbot.DefaultParams), v32 (twinbot.LegacyParams = the v3.2 behaviour) or any zoo name.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"spicerush/agent"
	"spicerush/agent/twinbot"
	"spicerush/agent/zoo"
	"spicerush/sim"
	"spicerush/twin"
)

func build(name, js string, seed int64) agent.Agent {
	switch name {
	case "v5", "v4", "v32":
		p := twinbot.DefaultParams()
		switch name {
		case "v32":
			p = twinbot.LegacyParams()
		case "v4":
			p = twinbot.V4Params()
		}
		if js != "" {
			if err := json.Unmarshal([]byte(js), &p); err != nil {
				fmt.Fprintln(os.Stderr, "bad params json:", err)
				os.Exit(2)
			}
		}
		return twinbot.New(name, p, seed)
	}
	a, ok := zoo.ByName(name, seed)
	if !ok {
		fmt.Fprintln(os.Stderr, "unknown agent", name)
		os.Exit(2)
	}
	return a
}

func expand(field string) []string {
	var out []string
	for _, f := range strings.Split(field, ",") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		n := 1
		if i := strings.Index(f, "*"); i > 0 {
			fmt.Sscanf(f[i+1:], "%d", &n)
			f = f[:i]
		}
		for k := 0; k < n; k++ {
			out = append(out, f)
		}
	}
	return out
}

type outcome struct {
	score  int64
	rank   int
	stores int
	paid   int64
	value  int
	best   int64 // best opponent score
}

func play(m sim.MapFile, field []string, test, js string, seed int64, ticks int) outcome {
	names := append([]string{test}, field...)
	agents := make([]agent.Agent, len(names))
	for i, nm := range names {
		j := ""
		if i == 0 {
			j = js
		}
		agents[i] = build(nm, j, seed*1000+int64(i))
	}
	p := twin.DefaultParams()
	p.PlayingTicks = ticks
	p.TickMs = 500
	res := sim.Run(m, agents, sim.Config{P: p, Seed: seed})
	o := outcome{score: res.Scores[0], stores: len(res.Stores[0]), paid: res.Paid[0], value: res.Value[0], rank: 1}
	for i := 1; i < len(res.Scores); i++ {
		if res.Scores[i] > res.Scores[0] {
			o.rank++
		}
		if res.Scores[i] > o.best {
			o.best = res.Scores[i]
		}
	}
	return o
}

func main() {
	maps := flag.String("maps", "practice-base,practice-fixed", "map names in sim/maps (or paths)")
	games := flag.Int("games", 6, "games per map")
	a := flag.String("a", "v5", "agent A")
	b := flag.String("b", "v4", "agent B")
	aj := flag.String("aj", "", "JSON params overriding A's defaults (twin agents only)")
	bj := flag.String("bj", "", "JSON params overriding B's defaults")
	field := flag.String("field", "leader*3,midpack*4,v32*2,economist,sniper,tierurgency,latesniper,ratingbuilder,supplyhog,baseline,cheapskate,maniac,dumper,leader",
		"opponents (name*count, comma separated)")
	ticks := flag.Int("ticks", 500, "playing ticks")
	seed0 := flag.Int64("seed", 1, "first seed")
	par := flag.Int("par", 8, "games in parallel")
	verbose := flag.Bool("v", false, "print every game")
	dump := flag.Bool("dump", false, "play one game per map with A and print the whole table")
	flag.Parse()
	if *dump {
		for _, mn := range strings.Split(*maps, ",") {
			m, err := sim.LoadMap(filepath.Join("sim", "maps", mn+".json"))
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			names := append([]string{*a}, expand(*field)...)
			agents := make([]agent.Agent, len(names))
			for i, nm := range names {
				j := ""
				if i == 0 {
					j = *aj
				}
				agents[i] = build(nm, j, *seed0*1000+int64(i))
			}
			p := twin.DefaultParams()
			p.PlayingTicks, p.TickMs = *ticks, 500
			res := sim.Run(m, agents, sim.Config{P: p, Seed: *seed0})
			idx := make([]int, len(names))
			for i := range idx {
				idx[i] = i
			}
			sort.Slice(idx, func(x, y int) bool { return res.Scores[idx[x]] > res.Scores[idx[y]] })
			fmt.Println("==", mn)
			for r, i := range idx {
				cost := float64(res.Rev[i]) - float64(res.Scores[i]-p.StartingBalance) - float64(res.Paid[i])
				fmt.Printf("%2d %-16s score %9d paid %6d stores %d pop %5d units %7d avgPx %5.1f unitCost %5.1f\n", r+1, fmt.Sprintf("%s#%d", names[i], i), res.Scores[i], res.Paid[i],
					len(res.Stores[i]), res.Value[i], res.Units[i], float64(res.Rev[i])/math.Max(1, float64(res.Units[i])), cost/math.Max(1, float64(res.Units[i])))
				if r < 8 {
					cr := sim.Costs(res.World, i, res.Lost)
					var offers []string
					var ks []int64
					for k := range cr.ByOffer {
						ks = append(ks, k)
					}
					sort.Slice(ks, func(a, b int) bool { return ks[a] < ks[b] })
					for _, k := range ks {
						offers = append(offers, fmt.Sprintf("%d:%.0fk", k, float64(cr.ByOffer[k])/1000))
					}
					fmt.Printf("      contracts %d spent %dk expiredQueued %dk finalContractValue %dk lostUnits %d offers %s\n", cr.Contracts, cr.Spent/1000, cr.ExpiredQueued/1000, cr.FinalValue/1000, cr.Lost, strings.Join(offers, " "))
				}
			}
		}
		return
	}

	fl := expand(*field)
	type job struct {
		mapName string
		m       sim.MapFile
		seed    int64
	}
	var jobs []job
	for _, mn := range strings.Split(*maps, ",") {
		path := mn
		if !strings.HasSuffix(path, ".json") {
			path = filepath.Join("sim", "maps", mn+".json")
		}
		m, err := sim.LoadMap(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "map", mn, err)
			os.Exit(2)
		}
		for g := 0; g < *games; g++ {
			jobs = append(jobs, job{mn, m, *seed0 + int64(g)})
		}
	}
	type pair struct {
		map_ string
		seed int64
		A, B outcome
	}
	results := make([]pair, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, *par)
	for i, j := range jobs {
		wg.Add(1)
		go func(i int, j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			oa := play(j.m, fl, *a, *aj, j.seed, *ticks)
			ob := play(j.m, fl, *b, *bj, j.seed, *ticks)
			results[i] = pair{j.mapName, j.seed, oa, ob}
		}(i, j)
	}
	wg.Wait()

	byMap := map[string][]pair{}
	var mapsSeen []string
	for _, r := range results {
		if _, ok := byMap[r.map_]; !ok {
			mapsSeen = append(mapsSeen, r.map_)
		}
		byMap[r.map_] = append(byMap[r.map_], r)
		if *verbose {
			fmt.Printf("%-16s seed %3d  A %9d (#%2d, %d st, paid %6d, pop %4d)  B %9d (#%2d, %d st, paid %6d, pop %4d)  best opp %9d\n",
				r.map_, r.seed, r.A.score, r.A.rank, r.A.stores, r.A.paid, r.A.value, r.B.score, r.B.rank, r.B.stores, r.B.paid, r.B.value, r.A.best)
		}
	}
	sort.Strings(mapsSeen)
	summary := func(label string, rs []pair) {
		var d, sa, sb, ra, rb, wa, wb []float64
		for _, r := range rs {
			d = append(d, float64(r.A.score-r.B.score))
			sa = append(sa, float64(r.A.score))
			sb = append(sb, float64(r.B.score))
			ra = append(ra, float64(r.A.rank))
			rb = append(rb, float64(r.B.rank))
			w := func(o outcome) float64 {
				if o.rank == 1 {
					return 1
				}
				return 0
			}
			wa = append(wa, w(r.A))
			wb = append(wb, w(r.B))
		}
		md, se := meanSE(d)
		ma, _ := meanSE(sa)
		mb, _ := meanSE(sb)
		mra, _ := meanSE(ra)
		mrb, _ := meanSE(rb)
		mwa, _ := meanSE(wa)
		mwb, _ := meanSE(wb)
		fmt.Printf("%-16s n=%3d  A %-4s %9.0f rank %5.2f win %4.0f%% | B %-4s %9.0f rank %5.2f win %4.0f%% | A-B %+9.0f ± %7.0f (%+.1f%%, t=%.1f)\n",
			label, len(rs), *a, ma, mra, 100*mwa, *b, mb, mrb, 100*mwb, md, se, 100*md/mb, md/math.Max(se, 1))
	}
	for _, mn := range mapsSeen {
		summary(mn, byMap[mn])
	}
	summary("ALL", results)
}

func meanSE(x []float64) (float64, float64) {
	if len(x) == 0 {
		return 0, 0
	}
	s := 0.0
	for _, v := range x {
		s += v
	}
	m := s / float64(len(x))
	if len(x) < 2 {
		return m, 0
	}
	ss := 0.0
	for _, v := range x {
		ss += (v - m) * (v - m)
	}
	return m, math.Sqrt(ss / float64(len(x)-1) / float64(len(x)))
}
