package twinbot

import (
	"sort"
	"testing"
	"time"

	"spicerush/agent"
	"spicerush/agent/zoo"
	"spicerush/sim"
	"spicerush/twin"
)

// timed wraps an agent and records how long each OnTick takes.
type timed struct {
	agent.Agent
	d []time.Duration
}

func (t *timed) OnTick(v agent.TickView) []agent.Action {
	s := time.Now()
	a := t.Agent.OnTick(v)
	t.d = append(t.d, time.Since(s))
	return a
}

// Decision time per tick on the competition map (60 stores, 20 teams) over a 500-tick game. With
// ticks as short as 20-30 ms the decision must take a small fraction of that.
func TestDecisionTimePerTick(t *testing.T) {
	m, err := sim.LoadMap("../../../maps/competition.json")
	if err != nil {
		t.Skip("maps/competition.json not generated (python3 tools/mapgen.py --all --out maps)")
	}
	p := twin.DefaultParams()
	p.PlayingTicks, p.RoundSeconds = 500, 1
	me := &timed{Agent: New("twin", DefaultParams(), 1)}
	ag := []agent.Agent{me}
	for i := 1; i < 20; i++ {
		o, _ := zoo.ByName([]string{"sniper", "tierurgency", "supplyhog", "ratingbuilder"}[i%4], int64(i))
		ag = append(ag, o)
	}
	sim.Run(sim.Config{Map: m, P: p, Seed: 1, SliceMs: 100}, ag)
	d := append([]time.Duration(nil), me.d...)
	sort.Slice(d, func(a, b int) bool { return d[a] < d[b] })
	p50, p99, worst := d[len(d)/2], d[len(d)*99/100], d[len(d)-1]
	t.Logf("OnTick over %d ticks: p50 %v, p99 %v, worst %v", len(d), p50, p99, worst)
	if p99 > 10*time.Millisecond {
		t.Errorf("p99 decision time %v exceeds the 10 ms budget", p99)
	}
}
