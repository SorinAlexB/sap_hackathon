package eval

import (
	"math"
	"math/rand"
	"testing"
)

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func TestLossComponents(t *testing.T) {
	g := []Game{{W: 110, WDefault: 100, WBestRival: 100}, {W: 90, WDefault: 100, WBestRival: 120}}
	p := DefaultLossParams()
	p.CVaRQ = 0.5
	total, growth, hinge, cvar, dq := Loss(g, p)
	if !near(growth, 0.005025, 1e-5) || !near(hinge, 0.125, 1e-9) || !near(cvar, 0.105361, 1e-5) || dq {
		t.Errorf("growth %v hinge %v cvar %v dq %v", growth, hinge, cvar, dq)
	}
	if !near(total, growth+p.Alpha*hinge+p.Beta*cvar, 1e-12) {
		t.Errorf("total %v", total)
	}
}

func TestLossDisqualifiesOnDNQ(t *testing.T) {
	if _, _, _, _, dq := Loss([]Game{{W: 1, WDefault: 1, WBestRival: 1, DNQ: true}}, DefaultLossParams()); !dq {
		t.Error("a game without a store must disqualify")
	}
}

func TestHingeClipsDegenerateRatios(t *testing.T) {
	_, _, h1, _, _ := Loss([]Game{{W: 1000, WDefault: 1000, WBestRival: 1}}, DefaultLossParams())
	_, _, h2, _, _ := Loss([]Game{{W: 2, WDefault: 2, WBestRival: 1}}, DefaultLossParams())
	if h1 != 0 || h2 != 0 {
		t.Errorf("winning ratios must give 0 hinge: %v %v", h1, h2)
	}
	_, _, h3, _, _ := Loss([]Game{{W: 1, WDefault: 1, WBestRival: 1000}}, DefaultLossParams())
	if !near(h3, 0.5, 1e-12) {
		t.Errorf("a crushing loss is clipped at ratio 0.5 -> hinge 0.5, got %v", h3)
	}
}

func TestBenjaminiHochberg(t *testing.T) {
	got := BenjaminiHochberg([]float64{0.04, 0.001, 0.3, 0.02}, 0.10)
	want := []bool{true, true, false, true}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestGamesForPower(t *testing.T) {
	if n := GamesForPower(0.05, 0.01, 0.05, 0.8); n < 195 || n > 199 {
		t.Errorf("n = %d, want ~197", n)
	}
}

func TestPairedBootstrap(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	var pos, null []float64
	for i := 0; i < 60; i++ {
		pos = append(pos, 0.02+0.01*rng.NormFloat64())
		null = append(null, 0.01*rng.NormFloat64())
	}
	if m, lo, _, p := PairedBootstrap(pos, 2000, 1); m < 0.015 || lo <= 0 || p > 0.01 {
		t.Errorf("clear effect: mean %v lo %v p %v", m, lo, p)
	}
	if _, _, _, p := PairedBootstrap(null, 2000, 1); p < 0.05 {
		t.Errorf("null effect looks significant: p %v", p)
	}
}

func TestDecideRejectsLuckyCell(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	var cells []Cell
	for i := 0; i < 30; i++ {
		var d []float64
		for k := 0; k < 16; k++ {
			d = append(d, 0.01*rng.NormFloat64())
		}
		cells = append(cells, Cell{Name: "null", Diff: d})
	}
	lucky := make([]float64, 16)
	for k := range lucky {
		lucky[k] = 0.004 + 0.01*rng.NormFloat64() // weak effect, p around 0.05 on its own
	}
	cells = append(cells, Cell{Name: "lucky", Diff: lucky})
	if v := Decide(cells, false); v.Adopt {
		t.Errorf("one weak cell among 31 must not be adopted: %+v", v)
	}
}

func TestDecideAdoptsClearAndRefusesDNQ(t *testing.T) {
	mk := func(m float64) []float64 {
		var d []float64
		for k := 0; k < 16; k++ {
			d = append(d, m+0.002*float64(k%3-1))
		}
		return d
	}
	good := []Cell{{Name: "a", Diff: mk(0.03)}, {Name: "b", Diff: mk(0.02)}, {Name: "c", Diff: mk(0.0)}}
	if v := Decide(good, false); !v.Adopt {
		t.Errorf("2 of 3 cells clearly positive: %+v", v)
	}
	good[2].DNQB = 1
	if v := Decide(good, false); v.Adopt {
		t.Error("any game without a store must refuse adoption")
	}
	// one positive cell, exactly neutral elsewhere: adopted only in neutral-elsewhere mode
	n := []Cell{{Name: "a", Diff: mk(0.05)}, {Name: "b", Diff: make([]float64, 16)}, {Name: "c", Diff: make([]float64, 16)}}
	if Decide(n, false).Adopt || !Decide(n, true).Adopt {
		t.Error("neutral-elsewhere rule")
	}
}
