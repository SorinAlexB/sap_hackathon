package league

import (
	"math"
	"math/rand"
	"testing"
)

func TestNashRockPaperScissors(t *testing.T) {
	// one seat vs a field: win 2, tie 1, lose 0
	pay := [][]float64{{1, 0, 2}, {2, 1, 0}, {0, 2, 1}}
	mix := Nash(pay, 20000)
	for _, w := range mix {
		if math.Abs(w-1.0/3) > 0.02 {
			t.Fatalf("mix %v", mix)
		}
	}
	if e := Exploitability(pay, mix); e > 0.01 {
		t.Errorf("exploitability %v", e)
	}
}

func TestNashDominatedStrategy(t *testing.T) {
	pay := [][]float64{{1, 0.5, 2}, {2, 1, 0.5}, {0.4, 0.3, 0.2}} // the third is strictly dominated
	if mix := Nash(pay, 20000); mix[2] > 0.01 {
		t.Errorf("dominated strategy weight %v", mix[2])
	}
}

func TestSamplerDrawsFromMixture(t *testing.T) {
	g := Game{Strategies: []Strategy{{Name: "economist", Kind: "zoo"}, {Name: "maniac", Kind: "zoo"}}, Nash: []float64{1, 0}}
	s := NewSampler(g)
	rng := rand.New(rand.NewSource(1))
	for k := 0; k < 100; k++ {
		if s.Draw(rng).Name != "economist" {
			t.Fatal("a zero-weight strategy was drawn")
		}
	}
}
