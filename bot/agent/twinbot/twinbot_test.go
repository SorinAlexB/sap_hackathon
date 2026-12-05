package twinbot

import (
	"fmt"
	"sort"
	"testing"

	"spicerush/agent"
	"spicerush/agent/zoo"
	"spicerush/sim"
	"spicerush/twin"
)

func defaultMap(t testing.TB) sim.MapSpec {
	m, err := sim.LoadMap("../../sim/testdata/default.json")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

type field func(seat int) agent.Agent

func play(t testing.TB, m sim.MapSpec, p twin.Params, seed int64, nOpp int, opp field, viewP *twin.Params) (sim.Result, int) {
	me := int(seed) % (nOpp + 1)
	var ag []agent.Agent
	for i := 0; i <= nOpp; i++ {
		if i == me {
			ag = append(ag, New("twin", DefaultParams(), seed))
		} else {
			ag = append(ag, opp(i))
		}
	}
	return sim.Run(sim.Config{Map: m, P: p, Seed: seed, JitterMs: 40, ViewP: viewP}, ag), me
}

func rank(r sim.Result, me int) int {
	k := 1
	for i, w := range r.NetWorth {
		if i != me && w > r.NetWorth[me] {
			k++
		}
	}
	return k
}

func summary(t *testing.T, label string, m sim.MapSpec, p twin.Params, games int, nOpp int, opp field, viewP *twin.Params) (wins, dnq int, ranks []int) {
	var mine, best []int64
	stock := 0
	for s := int64(1); s <= int64(games); s++ {
		r, me := play(t, m, p, s, nOpp, opp, viewP)
		k := rank(r, me)
		ranks = append(ranks, k)
		if k == 1 {
			wins++
		}
		if r.DNQ[me] {
			dnq++
		}
		other := int64(0)
		for i, w := range r.NetWorth {
			if i != me && w > other {
				other = w
			}
		}
		mine, best = append(mine, r.NetWorth[me]), append(best, other)
		stock += r.Stats[me].StockoutTicks
		if s == 1 {
			t.Logf("%s seed1: me=%d stores=%v spend=%d worth=%d stats=%+v | best rival %d", label, me, r.Stores[me], r.AuctionSpend[me], r.NetWorth[me], r.Stats[me], other)
		}
	}
	sort.Ints(ranks)
	t.Logf("%s: wins %d/%d dnq %d ranks %v mean worth %d vs best rival %d, stockout store-ticks %d",
		label, wins, games, dnq, ranks, mean(mine), mean(best), stock)
	return
}

func mean(x []int64) int64 {
	var s int64
	for _, v := range x {
		s += v
	}
	return s / int64(len(x))
}

func params(ticks int) twin.Params {
	p := twin.DefaultParams()
	p.PlayingTicks, p.RoundSeconds = ticks, 1
	return p
}

func TestVsNaive(t *testing.T) {
	m := defaultMap(t)
	wins, dnq, _ := summary(t, "vs7naive T50", m, params(50), 20, 7, func(int) agent.Agent { return zoo.NewNaive() }, nil)
	if wins != 20 || dnq != 0 {
		t.Errorf("want 20 wins, 0 dnq; got %d, %d", wins, dnq)
	}
}

func TestVsEconomists(t *testing.T) {
	m := defaultMap(t)
	for _, T := range []int{50, 300} {
		wins, dnq, _ := summary(t, fmt.Sprintf("vs7econ T%d", T), m, params(T), 20, 7, func(int) agent.Agent { return zoo.NewEconomist() }, nil)
		if dnq != 0 || wins < 14 {
			t.Errorf("T=%d: wins %d dnq %d", T, wins, dnq)
		}
	}
}

func TestSelfPlay(t *testing.T) {
	m := defaultMap(t)
	_, dnq, _ := summary(t, "vs7twin T300", m, params(300), 8, 7, func(i int) agent.Agent { return New("twin", DefaultParams(), int64(i*97)) }, nil)
	if dnq != 0 {
		t.Errorf("dnq %d", dnq)
	}
}

// The organisers' generator uses demandPerCustomer 1.66; the bot is told 1.5 and must adapt.
func TestWrongAnnouncedDemand(t *testing.T) {
	m := defaultMap(t)
	truth := params(50)
	truth.DPC = 1.66
	told := params(50)
	wins, dnq, _ := summary(t, "vs7econ T50 dpc1.66 told1.5", m, truth, 10, 7, func(int) agent.Agent { return zoo.NewEconomist() }, &told)
	if wins < 9 || dnq != 0 {
		t.Errorf("wins %d dnq %d", wins, dnq)
	}
}

// Rivals that all wait and then bid hard at the end: we must never finish without a store.
type lateHog struct {
	round int
	done  bool
}

func (h *lateHog) Name() string                         { return "latehog" }
func (h *lateHog) OnLobby(agent.WorldView)              {}
func (h *lateHog) OnTick(agent.TickView) []agent.Action { return nil }
func (h *lateHog) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	if len(v.Open) == 0 || v.Teams[v.Me].Stores >= 2 || v.Open[0].Leader == v.Me {
		return nil, nil
	}
	r := v.Open[0]
	if r.ID != h.round {
		h.round, h.done = r.ID, false
	}
	if h.done || len(v.Remaining) > 5 || r.MsLeft > 400 {
		return nil, nil
	}
	h.done = true
	return []agent.Bid{{RoundID: r.ID, Amount: r.HighBid + 1 + v.Teams[v.Me].Cash/3}}, nil
}

func TestNoStoreGuard(t *testing.T) {
	var m sim.MapSpec
	m.Suppliers = defaultMap(t).Suppliers
	for i := 0; i < 10; i++ {
		m.Stores = append(m.Stores, struct {
			Name  string `json:"name"`
			Shelf int    `json:"shelf"`
		}{"s", 300})
	}
	for z := 0; z < 5; z++ {
		m.Zones = append(m.Zones, struct {
			Name   string `json:"name"`
			Pop    int    `json:"pop"`
			Stores []int  `json:"stores"`
		}{"z", 200, []int{2 * z, 2*z + 1}})
	}
	dnq := 0
	for s := int64(1); s <= 200; s++ {
		r, me := play(t, m, params(50), s, 7, func(int) agent.Agent { return &lateHog{round: -1} }, nil)
		if r.DNQ[me] {
			dnq++
		}
	}
	if dnq != 0 {
		t.Errorf("no-store rounds: %d of 200", dnq)
	}
}

// Rivals that commit their own price in the last ~100 ms (after our shot) must not leave us
// without a store, and they must actually take stores from the field (else the test is empty).
func TestNoStoreAgainstLateSnipers(t *testing.T) {
	for _, mp := range []string{"famine", "default"} {
		m, err := sim.LoadMap("../../../maps/" + mp + ".json")
		if err != nil {
			t.Skip("maps not generated")
		}
		dnq, sniperWins := 0, 0
		for s := int64(1); s <= 50; s++ {
			ag := []agent.Agent{New("twin", DefaultParams(), s)}
			lat := []int{30}
			for i := 0; i < 7; i++ {
				ag = append(ag, zoo.NewLateSniper(s*10+int64(i)))
				lat = append(lat, 10)
			}
			p := params(500)
			p.RoundSeconds = 2
			r := sim.Run(sim.Config{Map: m, P: p, Seed: s, LatencyMs: lat, JitterMs: 40}, ag)
			if r.DNQ[0] {
				dnq++
			}
			for i := 1; i < 8; i++ {
				sniperWins += len(r.Stores[i])
			}
		}
		t.Logf("%s: no-store %d/50, stores taken by snipers %d", mp, dnq, sniperWins)
		if dnq != 0 || sniperWins == 0 {
			t.Errorf("%s: no-store %d, sniper stores %d", mp, dnq, sniperWins)
		}
	}
}
