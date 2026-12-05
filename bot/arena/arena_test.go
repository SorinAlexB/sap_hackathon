package arena

import (
	"testing"

	"spicerush/agent/twinbot"
	"spicerush/sim"
)

func defaultMap(t testing.TB) sim.MapSpec {
	m, err := sim.LoadMap("../sim/testdata/default.json")
	if err != nil {
		t.Fatal(err)
	}
	m.Teams = 8
	return m
}

func TestPlayIsDeterministicAndPaired(t *testing.T) {
	j := Job{Map: defaultMap(t), Field: "mixed", Ticks: 50, DPC: 1.5, Seed: 3, A: twinbot.DefaultParams()}
	a, b := Play(j), Play(j)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("row %d differs: %+v vs %+v", i, a[i], b[i])
		}
	}
	c, ok := Candidate(a, "cand")
	if !ok || len(a) != 8 || c.Rank < 1 {
		t.Errorf("rows %+v", a)
	}
	// a different seed reshuffles the seats
	j.Seed = 4
	if d := Play(j); d[0].Agent == a[0].Agent && d[1].Agent == a[1].Agent && d[2].Agent == a[2].Agent {
		t.Error("seats should be shuffled by the seed")
	}
}

func TestFields(t *testing.T) {
	m := defaultMap(t)
	for _, f := range []string{"mixed", "smart", "self"} {
		rows := Play(Job{Map: m, Field: f, Ticks: 50, DPC: 1.5, Seed: 1, A: twinbot.DefaultParams()})
		cnt := map[string]int{}
		for _, r := range rows {
			cnt[r.Agent]++
		}
		t.Logf("%s: %v", f, cnt)
		if cnt["cand"] != 1 || (f == "self" && cnt["alt"] != 1) {
			t.Errorf("%s: %v", f, cnt)
		}
	}
}

func TestBootstrapContainsMean(t *testing.T) {
	m, lo, hi := Bootstrap([]float64{1, 2, 3, 4, 5, 6, 7, 8}, 2000, 1)
	if m != 4.5 || lo > m || hi < m || lo < 1 || hi > 8 {
		t.Errorf("%v %v %v", m, lo, hi)
	}
}
