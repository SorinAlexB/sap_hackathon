package main

import (
	"math"
	"math/rand"
	"testing"

	"spicerush/agent/twinbot"
)

func sphere(x []float64) float64 {
	s := 0.0
	for _, v := range x {
		s += (v - 0.3) * (v - 0.3)
	}
	return s
}

func dist(x []float64) float64 { return math.Sqrt(sphere(x)) }

func TestCMAMinimisesSphere(t *testing.T) {
	x0 := make([]float64, 10)
	for i := range x0 {
		x0[i] = 0.5
	}
	c := NewCMA(x0, 0.2, 12, 1)
	for g := 0; g < 200; g++ {
		xs := c.Ask()
		l := make([]float64, len(xs))
		for i, x := range xs {
			l[i] = sphere(x)
		}
		c.Tell(xs, l)
	}
	if d := dist(c.Mean()); d > 1e-3 {
		t.Errorf("distance to optimum %v", d)
	}
}

func TestCMAHandlesNoise(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	x0 := make([]float64, 10)
	for i := range x0 {
		x0[i] = 0.5
	}
	c := NewCMA(x0, 0.2, 12, 2)
	for g := 0; g < 200; g++ {
		xs := c.Ask()
		l := make([]float64, len(xs))
		for i, x := range xs {
			for r := 0; r < 4; r++ { // re-evaluation: the standard noise remedy for CMA-ES
				l[i] += (sphere(x) + 0.01*rng.NormFloat64()) / 4
			}
		}
		c.Tell(xs, l)
	}
	// averaged noise sd 0.005: below distance sqrt(0.005) ~ 0.07 differences vanish in the noise, so the
	// optimiser can only be asked to reach that floor (it starts 0.63 away)
	if d := dist(c.Mean()); d > 0.1 {
		t.Errorf("distance to optimum under noise %v", d)
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	p := twinbot.DefaultParams()
	q := decode(encode(p))
	if q.Auction.Aggr != p.Auction.Aggr || q.Supply.DurCap != p.Supply.DurCap || q.Pricing.Every != p.Pricing.Every ||
		math.Abs(q.Supply.GapOverbid-p.Supply.GapOverbid) > 1e-9 || q.Auction.MustWinEase != p.Auction.MustWinEase {
		t.Errorf("round trip changed the defaults: %+v", q)
	}
}
