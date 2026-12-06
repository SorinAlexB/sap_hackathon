package arena

import (
	"math"
	"math/rand"
	"sort"

	"spicerush/agent"
	"spicerush/agent/twinbot"
)

// RealBidder is an opponent distilled from the two recorded live games (game 15, 13 teams, and the
// 20-team durlea game): it trades with our own engine (the top real teams operate about as well as
// ours) but bids like the real teams did. Observed regularities it reproduces:
//   - bids are sniped in the last 0.2-1.5 s, in only some rounds;
//   - premium stores (two zones / most customers) clear at 45-90% of the starting cash;
//   - ordinary stores clear at 0-55% and often go for a handful of coins (or stay unsold);
//   - a team that already owns a store bids less; a storeless team panics when stores run out.
type RealBidder struct {
	*twinbot.Bot
	rng   *rand.Rand
	q     []float64 // value percentile of each store (1 = best)
	round int
	v2    bool // real2: bidding fitted to the clearing prices of four live games
	plan  struct {
		bid    bool
		frac   float64
		shotMs int
		done   bool
	}
}

// NewRealBidder builds one distilled opponent.
func NewRealBidder(seed int64) *RealBidder {
	return &RealBidder{Bot: twinbot.New("real", twinbot.DefaultParams(), seed), rng: rand.New(rand.NewSource(seed)), round: -1}
}

// NewReal2Bidder builds an opponent whose bids are fitted to the clearing prices of four live games
// (game 15, the durlea game, practice games 20 and 67): every rival decides per round, by the
// store's zone count and its own store count, whether to bid and what share of its cash. Fitted
// quantiles of the clearing price, in thousands (empirical / model): two-zone stores 24/52/70/79/91
// vs 12/40/66/79/91; one-zone stores 0/0/3/19/36 vs 0/0/4/18/40; unsold stores 6.25 vs 6.0 a game.
func NewReal2Bidder(seed int64) *RealBidder {
	b := NewRealBidder(seed)
	b.v2 = true
	return b
}

func (b *RealBidder) Name() string { return "real" }

func (b *RealBidder) plan2(v agent.AuctionView, s int) {
	me := v.Teams[v.Me]
	storeless := 0
	for i, t := range v.Teams {
		if i != v.Me && t.Stores == 0 {
			storeless++
		}
	}
	var p, f float64
	if len(v.Stores[s].Zones) >= 2 {
		p = 0.243
		if me.Stores > 0 {
			p = 0.765
		}
		f = 0.078 + (0.957-0.078)*b.rng.Float64()
	} else {
		p = 0.069
		if me.Stores > 0 {
			p = 0.254
		}
		f = 0.553 * math.Pow(b.rng.Float64(), 2.937)
	}
	if me.Stores == 0 && float64(len(v.Remaining)+1) <= float64(storeless)+3.368 {
		p, f = 1, math.Max(f, 0.6+0.3*b.rng.Float64())
	}
	if me.Stores > 0 {
		f *= 0.8
	}
	b.plan.bid = b.rng.Float64() < p
	b.plan.frac = f
}

func (b *RealBidder) OnLobby(v agent.WorldView) {
	b.Bot.OnLobby(v)
	val := make([]float64, len(v.Stores))
	for s := range v.Stores {
		for _, z := range v.Stores[s].Zones {
			val[s] += float64(v.Zones[z].Pop) / math.Max(1, float64(len(v.Zones[z].Stores)))
		}
	}
	sorted := append([]float64(nil), val...)
	sort.Float64s(sorted)
	b.q = make([]float64, len(val))
	for s, x := range val {
		b.q[s] = float64(sort.SearchFloat64s(sorted, x)) / math.Max(1, float64(len(sorted)-1))
	}
}

func (b *RealBidder) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	if len(v.Open) == 0 || b.q == nil {
		return nil, nil
	}
	r := v.Open[0]
	me := v.Teams[v.Me]
	if r.ID != b.round {
		b.round = r.ID
		if b.v2 {
			b.plan2(v, r.Store)
			b.plan.shotMs = 200 + b.rng.Intn(1300)
			b.plan.done = false
			goto act
		}
		q := b.q[r.Store]
		p := 0.15 + 0.6*q*q
		storeless := 0
		for i, t := range v.Teams {
			if i != v.Me && t.Stores == 0 {
				storeless++
			}
		}
		panic := me.Stores == 0 && len(v.Remaining)+1 <= storeless+3
		if panic {
			p = 1
		}
		b.plan.bid = b.rng.Float64() < p
		if q >= 0.65 {
			b.plan.frac = 0.45 + 0.45*b.rng.Float64()
		} else {
			b.plan.frac = 0.35 * b.rng.Float64() * b.rng.Float64() * 2 * q
		}
		if me.Stores > 0 {
			b.plan.frac *= 0.7
		}
		if panic {
			b.plan.frac = math.Max(b.plan.frac, 0.6+0.3*b.rng.Float64())
		}
		b.plan.shotMs = 200 + b.rng.Intn(1300)
		b.plan.done = false
	}
act:
	if !b.plan.bid || b.plan.done || me.Stores >= v.P.MaxStoresPerTeam || r.Leader == v.Me || r.MsLeft > b.plan.shotMs {
		return nil, nil
	}
	b.plan.done = true
	amt := int64(b.plan.frac * float64(me.Cash))
	if amt < v.P.MinBid {
		amt = v.P.MinBid
	}
	if amt <= r.HighBid || amt > me.Cash {
		return nil, nil
	}
	return []agent.Bid{{RoundID: r.ID, Amount: amt}}, nil
}
