// Package twinbot composes the auction, supply, pricing and estimator policies into one Agent.
package twinbot

import (
	"math"

	"spicerush/agent"
	"spicerush/agent/auction"
	"spicerush/agent/estimator"
	"spicerush/agent/pricing"
	"spicerush/agent/supply"
	"spicerush/twin"
)

// Params bundle every tunable number of the bot (JSON-serialisable for --params files).
type Params struct {
	Auction   auction.Params
	Pricing   pricing.Params
	Supply    supply.Params
	Calibrate bool // learn DPC and K from our own sales

	// v5 rating guard: until the last HarvestFrac of the game, never price above RatingGuard x the
	// estimated zone average while our rating is below the ceiling (above it, RatingGuardTop: full
	// fulfilment's +0.004/tick offsets a price up to ~8% over the average). Live game 20: our price sat
	// 1-3 above the zone from tick 200, our rating lagged (3.5 vs 4.0+ at tick 300) and so did sales.
	RatingGuard    float64 // 0 = off
	RatingGuardTop float64
	HarvestFrac    float64
	Safe           bool // closed-form fallbacks only: static price, no rival model
}

// DefaultParams are the starting values before tuning.
func DefaultParams() Params {
	return Params{Auction: auction.DefaultParams(), Pricing: pricing.DefaultParams(), Supply: supply.DefaultParams(), Calibrate: true,
		RatingGuard: 0.97, RatingGuardTop: 1.07, HarvestFrac: 0.12}
}

// LegacyParams reproduce the v3.2 bot exactly: every v4 feature switched off. Used by the simulator
// as the baseline opponent, and usable live with --params as a fallback.
func LegacyParams() Params {
	p := DefaultParams()
	p.Auction.ReserveCap, p.Auction.ShotFloor, p.Auction.MarketCost = 0, 0, false
	p.Auction.Tiered = false
	p.Supply.KeepSlot, p.Supply.RenewBump = false, 0
	p.RatingGuard = 0
	return p
}

// V4Params reproduce bot_v4: the v5 changes switched off.
func V4Params() Params {
	p := DefaultParams()
	p.Auction.Tiered = false
	p.RatingGuard = 0
	p.Auction.RivalCap = false
	return p
}

// Bot is the winner-bot Agent.
type Bot struct {
	P     Params
	name  string
	auc   *auction.Decider
	price *pricing.Policy
	sup   *supply.Policy
	riv   *estimator.Rivals
	cal   *estimator.Calibrator

	prev     *agent.TickView
	prevSet  map[int]int64 // price in force during the next shopping step, per store
	prevAtSh map[int]int   // predicted stock at the next shopping step, per store
	cancels  map[int]bool  // contracts we asked to cancel after the previous view
	priced   map[int]bool

	memory      *Memory // from an earlier round, applied in OnLobby if the game is similar
	lobbyStores int
	lobbyTeams  int

	// Log receives one line per decision when set (live bot writes JSONL).
	Log func(kind string, fields map[string]interface{})
}

// New returns a bot.
func New(name string, p Params, seed int64) *Bot {
	if p.Safe {
		p.Pricing.RivalWeight = 0
	}
	b := &Bot{P: p, name: name, auc: auction.New(p.Auction, seed), price: pricing.New(p.Pricing),
		sup: supply.New(p.Supply), riv: estimator.NewRivals(),
		prevSet: map[int]int64{}, prevAtSh: map[int]int{}, cancels: map[int]bool{}, priced: map[int]bool{}}
	b.auc.Log = b.log
	return b
}

func (b *Bot) Name() string { return b.name }

func (b *Bot) OnLobby(v agent.WorldView) {
	b.lobbyStores, b.lobbyTeams = len(v.Stores), len(v.Teams)
	dpc, k := v.P.DPC, v.P.K
	if m := b.memory; m != nil && m.Similar(len(v.Stores), len(v.Teams)) {
		b.auc.Seed(m.Jumps, m.Rho)
		if m.DPC > 0 && m.K > 0 {
			dpc, k = m.DPC, m.K // calibration starts from what the last round measured
		}
		b.log("memory", map[string]interface{}{"applied": true, "jumps": len(m.Jumps), "rho": m.Rho, "dpc": m.DPC, "k": m.K})
	} else if m != nil {
		b.log("memory", map[string]interface{}{"applied": false, "stores": m.MapStores, "teams": m.Teams})
	}
	b.cal = estimator.NewCalibrator(dpc, k)
}

func (b *Bot) log(kind string, f map[string]interface{}) {
	if b.Log != nil {
		b.Log(kind, f)
	}
}

// OnAuction bids and parks the price of every store as soon as we own it.
func (b *Bot) OnAuction(v agent.AuctionView) ([]agent.Bid, []agent.Action) {
	var acts []agent.Action
	R := v.R()
	for _, s := range v.OwnedBy(v.Me) {
		if !b.priced[s] {
			b.priced[s] = true
			acts = append(acts, agent.Action{Kind: agent.SetPrice, Store: s, Price: agent.ParkPrice(R)})
		}
	}
	bids := b.auc.OnAuction(v)
	for _, x := range bids {
		b.log("bid", map[string]interface{}{"round": x.RoundID, "amount": x.Amount})
	}
	return bids, acts
}

// observe turns the last tick into calibration and rival-price observations.
func (b *Bot) observe(v agent.TickView) {
	p := b.prev
	if p == nil || v.Tick != p.Tick+1 {
		return
	}
	stockNow := map[int]int{}
	for _, m := range v.Mine {
		stockNow[m.ID] = m.Stock
	}
	var own []estimator.Own
	for _, m := range p.Mine {
		if _, ok := b.prevAtSh[m.ID]; !ok {
			continue
		}
		// exact stock at the shopping step: last stock plus deliveries of the contracts that were
		// ACTIVE at the start of this tick (not the supply plan's forecast)
		in := 0
		for _, c := range p.Contracts {
			if c.Store == m.ID && c.Status == twin.Active && c.Start <= p.Tick && c.End >= v.Tick && !b.cancels[c.ID] {
				in += c.Qty
			}
		}
		atShop := m.Stock + in
		if shelf := p.Stores[m.ID].Shelf; atShop > shelf {
			atShop = shelf
		}
		price := b.prevSet[m.ID]
		sold := atShop - stockNow[m.ID]
		if sold < 0 {
			sold = 0
		}
		pools := agent.Pools(p.WorldView, m.ID)
		model, _ := twin.StoreSales(pools, price, p.R(), 1<<30)
		demanded := sold
		if sold >= atShop && model > sold {
			demanded = model
		}
		own = append(own, estimator.Own{Store: m.ID, Price: price, Demanded: demanded, Sold: sold})
		if b.P.Calibrate && sold > 0 {
			st := p.Stores[m.ID]
			var cust []int
			for _, zi := range st.Zones {
				var total float64
				n := 0
				for _, j := range p.Zones[zi].Stores {
					if p.Stores[j].Owner >= 0 {
						total += p.Stores[j].Rating
						n++
					}
				}
				cust = append(cust, twin.Customers(p.Zones[zi].Pop, st.Rating, total, n))
			}
			// sold out: willing demand was at least what we sold
			b.cal.Add(estimator.Obs{Customers: cust, Price: price, Sold: sold, AvgList: p.AvgListPrice(), AtLeast: sold >= atShop})
		}
	}
	b.riv.Update(v, own)
}

// OnTick plans supply and prices for the next shopping step.
func (b *Bot) OnTick(v agent.TickView) []agent.Action {
	if b.cal == nil {
		b.cal = estimator.NewCalibrator(v.P.DPC, v.P.K)
	}
	b.observe(v)
	cal := b.cal.Best()
	if b.P.Calibrate {
		v.P.DPC, v.P.K = cal.DPC, cal.K
	}
	R := v.R()
	minList := float64(v.MinListPrice())
	c0 := minList * twin.CostPerDelivered(12, true)
	rivalPrice := func(s int) float64 {
		if b.P.Safe {
			return float64(agent.StaticPrice(R, c0))
		}
		return b.riv.PriceOf(s, float64(agent.StaticPrice(R, c0)))
	}
	// 1. expected sales at the unconstrained target price
	sales := map[int]float64{}
	for _, m := range v.Mine {
		p := b.price.Price(v, m.ID, c0, 1<<30, rivalPrice)
		w, _ := twin.StoreSales(agent.Pools(v.WorldView, m.ID), p, R, 1<<30)
		sales[m.ID] = float64(w)
	}
	// 2. supply plan
	plan := b.sup.Plan(v, sales)
	acts := plan.Actions
	b.cancels = map[int]bool{}
	for _, a := range acts {
		if a.Kind == agent.Cancel {
			b.cancels[a.ContractID] = true
		}
	}
	// 3. final prices given the stock that will be on the shelf
	for _, m := range v.Mine {
		c := plan.UnitCost[m.ID]
		if c <= 0 {
			c = c0
		}
		atShop := plan.StockNext[m.ID]
		p := b.price.Price(v, m.ID, c, atShop, rivalPrice)
		p = b.ratingGuard(v, m.ID, p, c, atShop, rivalPrice)
		if v.Tick >= v.P.PlayingTicks {
			continue
		}
		if p != m.Price {
			acts = append(acts, agent.Action{Kind: agent.SetPrice, Store: m.ID, Price: p})
		}
		b.prevSet[m.ID] = p
		b.prevAtSh[m.ID] = atShop
		b.log("price", map[string]interface{}{"tick": v.Tick, "store": m.ID, "price": p, "stock": atShop,
			"sales": sales[m.ID], "cost": math.Round(c*100) / 100, "dpc": cal.DPC, "k": cal.K, "calibrated": cal.Confident})
	}
	pv := v
	b.prev = &pv
	return acts
}

// ratingGuard caps the price at a share of the estimated zone average (see Params.RatingGuard).
// It never prices below cost+5% or below the price that clears the stock on the shelf (an empty
// shelf costs more rating than a high price).
func (b *Bot) ratingGuard(v agent.TickView, store int, p int64, c float64, atShop int, rivalPrice func(int) float64) int64 {
	if b.P.RatingGuard <= 0 || atShop <= 0 || float64(v.Tick) >= (1-b.P.HarvestFrac)*float64(v.P.PlayingTicks) {
		return p
	}
	st := v.Stores[store]
	sum, w := 0.0, 0.0
	for _, z := range st.Zones {
		var avg float64
		if a, ok := b.riv.ZoneAvg[z]; ok && a > 0 {
			avg = a
		} else {
			num, den := 0.0, 0.0
			for _, j := range v.Zones[z].Stores {
				if j != store && v.Stores[j].Owner >= 0 {
					if _, known := b.riv.Price[j]; known {
						num += v.Stores[j].Rating * rivalPrice(j)
						den += v.Stores[j].Rating
					}
				}
			}
			if den == 0 {
				continue
			}
			avg = num / den
		}
		sum += avg * float64(v.Zones[z].Pop)
		w += float64(v.Zones[z].Pop)
	}
	if w == 0 {
		return p
	}
	f := b.P.RatingGuard
	if st.Rating >= v.P.MaxRating-0.01 {
		f = b.P.RatingGuardTop
	}
	limit := int64(math.Floor(sum / w * f))
	if floor := int64(math.Ceil(c * 1.05)); limit < floor {
		limit = floor
	}
	pools := agent.Pools(v.WorldView, store)
	for limit < p {
		if willing, _ := twin.StoreSales(pools, limit, v.R(), atShop); willing <= atShop {
			break
		}
		limit++ // too cheap for the stock we have: raise until the shelf clears
	}
	if limit < p {
		return limit
	}
	return p
}
