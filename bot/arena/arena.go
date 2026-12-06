// Package arena plays tournament games in the simulator: fields of opponents, seat shuffling,
// result rows and paired statistics. cmd/tourney and cmd/tune are thin wrappers around it.
package arena

import (
	"math"
	"math/rand"
	"sort"

	"spicerush/agent"
	"spicerush/agent/twinbot"
	"spicerush/agent/zoo"
	"spicerush/league"
	"spicerush/sim"
	"spicerush/twin"
)

// Job is one game.
type Job struct {
	Map     sim.MapSpec
	Field   string  // mixed | smart | self
	Ticks   int     // PLAYING ticks
	DPC     float64 // true demandPerCustomer
	TellDPC float64 // what agents are told (0 = the truth)
	Seed    int64
	A       twinbot.Params  // the candidate
	B       *twinbot.Params // self field: seat-1 variant; nil = A with Safe set
	Teams   int             // 0 = map's team count
	Trace   bool            // record per-tick store state (PlayFull)
	Memory  *twinbot.Memory // given to the candidate before the game
	Out     *twinbot.Memory // receives the candidate's memory after the game
	Sampler *league.Sampler // field "nash": opponents drawn from this equilibrium mix
}

// Row is one agent's result in one game.
type Row struct {
	Map, Field     string
	Ticks          int
	DPC            float64
	Seed           int64
	Agent          string
	Seat           int
	NetWorth       int64
	Rank, Stores   int
	Spend          int64
	Stockout, Lost int
	Sold           int
	DNQ            bool
	BestRival      int64 // best other net worth in this game
}

var sniperNames = []string{"latesniper", "tierurgency", "latesniper", "supplyhog"}

var smartNames = []string{"tierurgency", "sniper", "supplyhog", "ratingbuilder"}

var mixedNames = []string{"economist", "sniper", "ratingbuilder", "supplyhog", "tierurgency", "baseline", "dumper", "maniac", "cheapskate", "naive"}

// TeamCount is the number of teams for a job.
func (j Job) TeamCount() int {
	if j.Teams > 0 {
		return j.Teams
	}
	if j.Map.Teams > 0 {
		return j.Map.Teams
	}
	if n := len(j.Map.Stores) / 3; n >= 2 {
		return n
	}
	return 2
}

// Params are the simulator settings for a job.
func (j Job) Params() twin.Params {
	p := twin.DefaultParams()
	p.PlayingTicks, p.RoundSeconds, p.DPC = j.Ticks, 3, j.DPC
	return p
}

// Play runs one game and returns a row per seat. Seat 0..n-1 order is shuffled by the seed;
// the candidate sits in a seat chosen by the seed.
func Play(j Job) []Row {
	rows, _ := PlayFull(j)
	return rows
}

// PlayFull is Play that also returns the simulator result (trace, stats).
func PlayFull(j Job) ([]Row, sim.Result) {
	n := j.TeamCount()
	rng := rand.New(rand.NewSource(j.Seed*7919 + 13))
	seat := rng.Perm(n) // seat[k] = team index of the k-th player in field order
	agents := make([]agent.Agent, n)
	var cand *twinbot.Bot
	names := make([]string, n)
	for k := 0; k < n; k++ {
		t := seat[k]
		var a agent.Agent
		name := ""
		switch {
		case k == 0:
			cb := twinbot.New("cand", j.A, j.Seed*31+int64(k))
			if j.Memory != nil {
				cb.SetMemory(*j.Memory)
			}
			cand = cb
			a, name = cb, "cand"
		case j.Field == "self" && k == 1:
			b := j.A
			if j.B != nil {
				b = *j.B
			} else {
				b.Safe = true
			}
			a, name = twinbot.New("alt", b, j.Seed*31+int64(k)), "alt"
		case j.Field == "self":
			a, name = twinbot.New("copy", j.A, j.Seed*31+int64(k)), "copy"
		case j.Field == "nash" && j.Sampler != nil:
			st := j.Sampler.Draw(rng)
			a, name = st.Make(j.Seed*17+int64(k)), st.Name
		case j.Field == "real2":
			a, name = NewReal2Bidder(j.Seed*17+int64(k)), "real"
		case j.Field == "real":
			a, name = NewRealBidder(j.Seed*17+int64(k)), "real"
		case j.Field == "snipers":
			name = sniperNames[(k-1)%len(sniperNames)]
			a, _ = zoo.ByName(name, j.Seed*17+int64(k))
		case j.Field == "smart":
			// strong opponents that still trade in long games (the Economist baseline cannot afford
			// 180-tick contracts, see SONNET_HANDOFF.md)
			name = smartNames[(k-1)%len(smartNames)]
			a, _ = zoo.ByName(name, j.Seed*17+int64(k))
		default: // mixed
			name = mixedNames[(k-1)%len(mixedNames)]
			a, _ = zoo.ByName(name, j.Seed*17+int64(k))
		}
		agents[t], names[t] = a, name
	}
	lat := make([]int, n)
	for t := range lat {
		lat[t] = 30
		if names[t] == "latesniper" {
			lat[t] = 10 // its bid lands after everyone else's
		}
	}
	cfg := sim.Config{Map: j.Map, P: j.Params(), Seed: j.Seed, LatencyMs: lat, JitterMs: 40, SliceMs: 50, Trace: j.Trace}
	if j.TellDPC > 0 {
		told := cfg.P
		told.DPC = j.TellDPC
		cfg.ViewP = &told
	}
	res := sim.Run(cfg, agents)
	if j.Out != nil && cand != nil {
		*j.Out = cand.Memory()
	}
	rows := make([]Row, n)
	for t := 0; t < n; t++ {
		rank, best := 1, int64(math.MinInt64)
		for u := 0; u < n; u++ {
			if u != t {
				if res.NetWorth[u] > res.NetWorth[t] {
					rank++
				}
				if res.NetWorth[u] > best {
					best = res.NetWorth[u]
				}
			}
		}
		st := res.Stats[t]
		rows[t] = Row{Map: j.Map.Name, Field: j.Field, Ticks: j.Ticks, DPC: j.DPC, Seed: j.Seed, Agent: names[t], Seat: t,
			NetWorth: res.NetWorth[t], Rank: rank, Stores: len(res.Stores[t]), Spend: res.AuctionSpend[t],
			Stockout: st.StockoutTicks, Lost: st.LostUnits, Sold: st.UnitsSold, DNQ: res.DNQ[t], BestRival: best}
	}
	return rows, res
}

// Candidate returns the rows of the named agent.
func Candidate(rows []Row, name string) (Row, bool) {
	for _, r := range rows {
		if r.Agent == name {
			return r, true
		}
	}
	return Row{}, false
}

// Score is the tuning objective for one game: net worth relative to the best rival.
func Score(r Row) float64 {
	if r.BestRival <= 0 {
		return 1
	}
	return float64(r.NetWorth) / float64(r.BestRival)
}

// Bootstrap returns the mean of x and its 95% bootstrap interval.
func Bootstrap(x []float64, resamples int, seed int64) (mean, lo, hi float64) {
	if len(x) == 0 {
		return
	}
	for _, v := range x {
		mean += v
	}
	mean /= float64(len(x))
	rng := rand.New(rand.NewSource(seed))
	means := make([]float64, resamples)
	for i := range means {
		s := 0.0
		for range x {
			s += x[rng.Intn(len(x))]
		}
		means[i] = s / float64(len(x))
	}
	sort.Float64s(means)
	return mean, means[int(0.025*float64(resamples))], means[int(0.975*float64(resamples))]
}
