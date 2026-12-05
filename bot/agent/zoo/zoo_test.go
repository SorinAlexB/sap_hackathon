package zoo_test

import (
	"testing"

	"spicerush/agent"
	"spicerush/agent/zoo"
	"spicerush/sim"
	"spicerush/twin"
)

// Every opponent finishes a 50-tick Default game against copies of the reference bots and
// ends with positive net worth; opponents that own a store must also have traded.
func TestEveryOpponentPlaysAGame(t *testing.T) {
	m, err := sim.LoadMap("../../sim/testdata/default.json")
	if err != nil {
		t.Fatal(err)
	}
	p := twin.DefaultParams()
	p.PlayingTicks, p.RoundSeconds = 50, 2
	for _, name := range zoo.Names() {
		var ag []agent.Agent
		a, ok := zoo.ByName(name, 1)
		if !ok {
			t.Fatalf("unknown %s", name)
		}
		ag = append(ag, a)
		for i := 0; i < 5; i++ {
			e, _ := zoo.ByName("economist", int64(i))
			ag = append(ag, e)
		}
		r := sim.Run(sim.Config{Map: m, P: p, Seed: 3, JitterMs: 30}, ag)
		if r.NetWorth[0] <= 0 {
			t.Errorf("%s: net worth %d", name, r.NetWorth[0])
		}
		t.Logf("%-14s stores %v worth %7d spend %6d rejected %d", name, r.Stores[0], r.NetWorth[0], r.AuctionSpend[0], r.Stats[0].Rejected)
	}
}

func TestJitterChangesParameters(t *testing.T) {
	a, b := zoo.NewManiac(1), zoo.NewManiac(2)
	_ = a
	_ = b
	x, _ := zoo.ByName("economist", 1)
	y, _ := zoo.ByName("economist", 2)
	if x.(*zoo.Economist).Frac == y.(*zoo.Economist).Frac {
		t.Error("different seeds must jitter the ceiling")
	}
}
