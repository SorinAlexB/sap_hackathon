// Command tourney runs simulator tournaments and writes one CSV row per agent per game.
//
//	go run ./cmd/tourney --maps ../maps --fields mixed,smart,self --games 20 --ticks 50,300 --dpc 1.5,1.66 --out results.csv
//	go run ./cmd/tourney --maps ../maps --compare alt.json ...   # paired A/B on identical seeds and seats
//
// --params FILE sets the candidate (default twinbot.DefaultParams). Maps are the JSON files written by
// tools/mapgen.py. Games run in parallel; the summary at the end is per (map, field, ticks).
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"spicerush/agent/twinbot"
	"spicerush/arena"
	"spicerush/eval"
	"spicerush/league"
	"spicerush/sim"
)

func loadParams(path string) twinbot.Params {
	p := twinbot.DefaultParams()
	if path == "" {
		return p
	}
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, &p)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "params:", err)
		os.Exit(1)
	}
	return p
}

func floats(s string) []float64 {
	var out []float64
	for _, x := range strings.Split(s, ",") {
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		out = append(out, f)
	}
	return out
}

func main() {
	maps := flag.String("maps", "", "directory with map .json files (tools/mapgen.py)")
	only := flag.String("only", "", "comma-separated map names to use (default: all)")
	fields := flag.String("fields", "mixed,smart", "mixed,smart,self")
	games := flag.Int("games", 10, "games per (map, field, ticks, dpc)")
	ticks := flag.String("ticks", "50,300", "PLAYING ticks, comma separated")
	dpcs := flag.String("dpc", "1.5", "true demandPerCustomer values, comma separated")
	tell := flag.Float64("tell-dpc", 0, "announce this demandPerCustomer to agents instead of the truth (0 = truth)")
	seed := flag.Int64("seed", 1, "first seed")
	params := flag.String("params", "", "candidate twinbot.Params JSON")
	compare := flag.String("compare", "", "alternative twinbot.Params JSON: paired A/B on identical seeds")
	out := flag.String("out", "results.csv", "CSV output")
	mixture := flag.String("mixture", "", "league game JSON for the \"nash\" field")
	neutral := flag.Bool("neutral", false, "gate: a change that acts only in some cells may be adopted if it is neutral elsewhere")
	memoryAB := flag.Bool("memory-ab", false, "paired test of learning between rounds: round 2 with vs without round 1's memory")
	printDefaults := flag.Bool("print-defaults", false, "print the default twinbot.Params as JSON and exit")
	traceOut := flag.String("trace", "", "also write the first game's per-tick store trace to this CSV (for tools/charts.py)")
	flag.Parse()
	if *printDefaults {
		b, _ := json.MarshalIndent(twinbot.DefaultParams(), "", "  ")
		fmt.Println(string(b))
		return
	}

	files, _ := filepath.Glob(filepath.Join(*maps, "*.json"))
	keep := map[string]bool{}
	for _, n := range strings.Split(*only, ",") {
		if n != "" {
			keep[n] = true
		}
	}
	var specs []sim.MapSpec
	for _, f := range files {
		m, err := sim.LoadMap(f)
		if err != nil || len(m.Stores) == 0 {
			continue
		}
		if len(keep) == 0 || keep[m.Name] {
			specs = append(specs, m)
		}
	}
	if len(specs) == 0 {
		fmt.Fprintln(os.Stderr, "no maps found; run: python3 tools/mapgen.py --all --out maps")
		os.Exit(2)
	}
	var sampler *league.Sampler
	if *mixture != "" {
		g, err := league.Load(*mixture)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		sp := league.NewSampler(g)
		sampler = &sp
	}
	A := loadParams(*params)
	var B *twinbot.Params
	if *compare != "" {
		b := loadParams(*compare)
		B = &b
	}
	var jobs []arena.Job
	for _, m := range specs {
		for _, f := range strings.Split(*fields, ",") {
			for _, t := range floats(*ticks) {
				for _, d := range floats(*dpcs) {
					for g := 0; g < *games; g++ {
						jobs = append(jobs, arena.Job{Map: m, Field: f, Ticks: int(t), DPC: d, TellDPC: *tell, Seed: *seed + int64(g), A: A, B: B, Sampler: sampler})
					}
				}
			}
		}
	}
	if *traceOut != "" && len(jobs) > 0 {
		j := jobs[0]
		j.Trace = true
		rows, res := arena.PlayFull(j)
		tf, err := os.Create(*traceOut)
		if err == nil {
			tw := csv.NewWriter(tf)
			tw.Write([]string{"tick", "store", "owner", "agent", "stock", "sold", "demanded", "price", "rating"})
			for _, t := range res.Trace {
				tw.Write([]string{strconv.Itoa(t.Tick), strconv.Itoa(t.Store), strconv.Itoa(t.Owner), rows[t.Owner].Agent, strconv.Itoa(t.Stock),
					strconv.Itoa(t.Sold), strconv.Itoa(t.Demanded), strconv.FormatInt(t.Price, 10), fmt.Sprintf("%.6f", t.Rating)})
			}
			tw.Flush()
			tf.Close()
		}
	}
	if *memoryAB {
		runMemoryAB(jobs)
		return
	}
	type result struct {
		job  arena.Job
		a, b []arena.Row
	}
	results := make([]result, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i, j := range jobs {
		wg.Add(1)
		go func(i int, j arena.Job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i].job = j
			if *compare != "" && j.Field != "self" {
				// same seed, same seats: only the candidate's parameters differ
				results[i].a = arena.Play(j)
				jb := j
				jb.A = *B
				results[i].b = arena.Play(jb)
			} else {
				results[i].a = arena.Play(j)
			}
		}(i, j)
	}
	wg.Wait()

	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	w := csv.NewWriter(f)
	w.Write([]string{"map", "field", "ticks", "dpc", "seed", "variant", "agent", "seat", "net_worth", "rank", "stores", "auction_spend", "stockout_ticks", "lost_units", "units_sold", "dnq"})
	emit := func(variant string, rows []arena.Row) {
		for _, r := range rows {
			w.Write([]string{r.Map, r.Field, strconv.Itoa(r.Ticks), fmt.Sprint(r.DPC), strconv.FormatInt(r.Seed, 10), variant, r.Agent, strconv.Itoa(r.Seat),
				strconv.FormatInt(r.NetWorth, 10), strconv.Itoa(r.Rank), strconv.Itoa(r.Stores), strconv.FormatInt(r.Spend, 10),
				strconv.Itoa(r.Stockout), strconv.Itoa(r.Lost), strconv.Itoa(r.Sold), strconv.FormatBool(r.DNQ)})
		}
	}
	type agg struct {
		n, wins, dnq int
		rank, ratio  []float64
		diff         []float64
		dnqB         int
	}
	sum := map[string]*agg{}
	var keys []string
	var lossA, lossB []eval.Game
	for _, r := range results {
		emit("A", r.a)
		if r.b != nil {
			emit("B", r.b)
		}
		key := fmt.Sprintf("%-12s %-6s T=%-5d dpc=%.2f", r.job.Map.Name, r.job.Field, r.job.Ticks, r.job.DPC)
		s := sum[key]
		if s == nil {
			s = &agg{}
			sum[key] = s
			keys = append(keys, key)
		}
		c, ok := arena.Candidate(r.a, "cand")
		if !ok {
			continue
		}
		s.n++
		s.rank = append(s.rank, float64(c.Rank))
		s.ratio = append(s.ratio, arena.Score(c))
		if c.Rank == 1 {
			s.wins++
		}
		if c.DNQ {
			s.dnq++
		}
		if r.b != nil {
			if cb, ok := arena.Candidate(r.b, "cand"); ok {
				lossA = append(lossA, eval.Game{W: c.NetWorth, WDefault: c.NetWorth, WBestRival: c.BestRival, DNQ: c.DNQ})
				lossB = append(lossB, eval.Game{W: cb.NetWorth, WDefault: c.NetWorth, WBestRival: cb.BestRival, DNQ: cb.DNQ})
				s.diff = append(s.diff, float64(cb.NetWorth-c.NetWorth)/float64(max64(1, c.NetWorth)))
				if cb.DNQ {
					s.dnqB++
				}
			}
		}
	}
	w.Flush()
	f.Close()
	sort.Strings(keys)
	for _, k := range keys {
		s := sum[k]
		mr, _, _ := arena.Bootstrap(s.rank, 1, 1)
		mq, _, _ := arena.Bootstrap(s.ratio, 1, 1)
		line := fmt.Sprintf("%s  games %3d  wins %3d  mean rank %5.2f  worth/best-rival %5.2f  DNQ %d", k, s.n, s.wins, mr, mq, s.dnq)
		if len(s.diff) > 0 {
			m, lo, hi := arena.Bootstrap(s.diff, 4000, 1)
			line += fmt.Sprintf("  | B vs A: %+.1f%% [%+.1f%%, %+.1f%%] DNQ(B) %d", 100*m, 100*lo, 100*hi, s.dnqB)
		}
		fmt.Println(line)
	}
	if len(lossB) > 0 {
		lp := eval.DefaultLossParams()
		ta, ga, ha, ca, _ := eval.Loss(lossA, lp)
		tb, gb, hb, cb, dqb := eval.Loss(lossB, lp)
		fmt.Printf("loss A %.4f (growth %+.4f hinge %.4f cvar %.4f)\n", ta, ga, ha, ca)
		fmt.Printf("loss B %.4f (growth %+.4f hinge %.4f cvar %.4f)%s\n", tb, gb, hb, cb, map[bool]string{true: "  DISQUALIFIED", false: ""}[dqb])
		var cells []eval.Cell
		for _, k := range keys {
			if s := sum[k]; len(s.diff) > 0 {
				cells = append(cells, eval.Cell{Name: strings.Join(strings.Fields(k), " "), Diff: s.diff, DNQB: s.dnqB})
			}
		}
		v := eval.Decide(cells, *neutral)
		verdict := "reject"
		if v.Adopt && tb < ta {
			verdict = "adopt"
		} else if v.Adopt {
			v.Reason += ", but the loss is not lower"
		}
		fmt.Printf("VERDICT: %s (%s) %v\n", verdict, v.Reason, v.Significant)
	}
	fmt.Println("rows written to", *out)
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// runMemoryAB plays each job as round 1, then round 2 (new seed, same map and field) once with the
// candidate's round-1 memory and once without, and reports the paired gain.
func runMemoryAB(jobs []arena.Job) {
	type pair struct {
		key       string
		with, wo  int64
		dnqW, dnq bool
	}
	out := make([]pair, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i, j := range jobs {
		wg.Add(1)
		go func(i int, j arena.Job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var m twinbot.Memory
			r1 := j
			r1.Out = &m
			arena.Play(r1)
			r2 := j
			r2.Seed = j.Seed + 1000
			without, _ := arena.Candidate(arena.Play(r2), "cand")
			r2.Memory = &m
			with, _ := arena.Candidate(arena.Play(r2), "cand")
			out[i] = pair{fmt.Sprintf("%-12s %-7s T=%d", j.Map.Name, j.Field, j.Ticks), with.NetWorth, without.NetWorth, with.DNQ, without.DNQ}
		}(i, j)
	}
	wg.Wait()
	by := map[string][]float64{}
	dnq := map[string][2]int{}
	var keys []string
	for _, p := range out {
		if _, ok := by[p.key]; !ok {
			keys = append(keys, p.key)
		}
		by[p.key] = append(by[p.key], float64(p.with-p.wo)/float64(max64(1, p.wo)))
		d := dnq[p.key]
		if p.dnqW {
			d[0]++
		}
		if p.dnq {
			d[1]++
		}
		dnq[p.key] = d
	}
	sort.Strings(keys)
	for _, k := range keys {
		m, lo, hi := arena.Bootstrap(by[k], 4000, 1)
		fmt.Printf("%s  memory vs none: %+.1f%% [%+.1f%%, %+.1f%%]  no-store with/without %d/%d\n", k, 100*m, 100*lo, 100*hi, dnq[k][0], dnq[k][1])
	}
}
