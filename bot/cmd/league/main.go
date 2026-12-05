// Command league runs empirical game-theoretic analysis (PSRO meta-game) for the bot.
//
//	go run ./cmd/league build  --maps ../maps --only competition,default --ticks 500 --games 4 --out ../results/league0.json
//	go run ./cmd/league extend --in ../results/league0.json --params cand.json --name twin1 --out ../results/league1.json
//	go run ./cmd/league show   --in ../results/league1.json
//
// build: pool = every zoo opponent + the twin bot with default and with --safe parameters; estimates the
// payoff table (one seat against a field of another strategy), the Nash mix and its exploitability.
// extend: adds one twin strategy (a best response found by cmd/tune --fields nash) and re-solves.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"spicerush/agent/twinbot"
	"spicerush/agent/zoo"
	"spicerush/league"
	"spicerush/sim"
)

func loadMaps(dir, only string) []sim.MapSpec {
	var out []sim.MapSpec
	for _, n := range strings.Split(only, ",") {
		m, err := sim.LoadMap(filepath.Join(dir, n+".json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		out = append(out, m)
	}
	return out
}

func show(g league.Game) {
	idx := make([]int, len(g.Nash))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return g.Nash[idx[a]] > g.Nash[idx[b]] })
	fmt.Printf("Nash mix (exploitability %.4f):\n", g.Exploitability)
	for _, i := range idx {
		vs := 0.0
		for j, w := range g.Nash {
			vs += w * g.Payoff[i][j]
		}
		fmt.Printf("  %-16s weight %.3f   payoff vs mix %.3f\n", g.Strategies[i].Name, g.Nash[i], vs)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: league build|extend|show [flags]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	maps := fs.String("maps", "../maps", "map directory")
	only := fs.String("only", "competition,default", "maps")
	ticks := fs.Int("ticks", 500, "PLAYING ticks")
	games := fs.Int("games", 4, "games per map per payoff cell")
	seed := fs.Int64("seed", 31, "seed")
	in := fs.String("in", "", "input game")
	out := fs.String("out", "", "output game")
	params := fs.String("params", "", "extend: twinbot.Params JSON of the new strategy")
	name := fs.String("name", "", "extend: name of the new strategy")
	fs.Parse(os.Args[2:])

	switch os.Args[1] {
	case "build":
		var pool []league.Strategy
		for _, n := range zoo.Names() {
			pool = append(pool, league.Strategy{Name: n, Kind: "zoo"})
		}
		d := twinbot.DefaultParams()
		safe := d
		safe.Safe = true
		pool = append(pool, league.Strategy{Name: "twin", Kind: "twin", Params: &d}, league.Strategy{Name: "twin-safe", Kind: "twin", Params: &safe})
		g := league.Game{Strategies: pool}
		g.Payoff = league.Payoff(pool, loadMaps(*maps, *only), *ticks, *games, *seed)
		g.Nash = league.Nash(g.Payoff, 20000)
		g.Exploitability = league.Exploitability(g.Payoff, g.Nash)
		g.Save(*out)
		show(g)
	case "extend":
		g, err := league.Load(*in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		p := twinbot.DefaultParams()
		b, err := os.ReadFile(*params)
		if err == nil {
			err = json.Unmarshal(b, &p)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		before := league.Exploitability(g.Payoff, g.Nash)
		g = league.Extend(g, league.Strategy{Name: *name, Kind: "twin", Params: &p}, loadMaps(*maps, *only), *ticks, *games, *seed)
		old := append(append([]float64(nil), g.Nash...), 0)
		gain := 0.0
		for j, w := range old[:len(old)-1] {
			gain += w * g.Payoff[len(g.Strategies)-1][j]
		}
		g.Nash = league.Nash(g.Payoff, 20000)
		g.Exploitability = league.Exploitability(g.Payoff, g.Nash)
		g.Save(*out)
		fmt.Printf("new strategy %s: payoff vs the previous mix %.3f (previous exploitability %.4f)\n", *name, gain, before)
		show(g)
	case "show":
		g, err := league.Load(*in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		show(g)
	}
}
