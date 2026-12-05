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

func (b *RealBidder) Name() string { return "real" }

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
