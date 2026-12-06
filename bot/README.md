# bot_v6 (SpiceRush)

v6 = the v5 from `bot_v5.zip` plus two changes: the big shot only on the top ~4 stores (BigQ 0.9 instead of 0.8,
see "Store choice from real games" below), and the decision log written by default to `round.jsonl`.
Everything below that mentions "v5" describes the code that v6 continues.

# bot_v5 notes

v5 = bot_v4 + a new auction policy built from the live games v4 played as **Wildcard2**
(game 20: 13th of 19 with 1.25M, leader 1.87M; next game: 14th of 19 with 1.18M).
Run it exactly like v4 (`./spicerush-bot --server ... --api-key ... --ticks 500`).
`--legacy` still gives v3.2. In the simulator, `-a v5 -b v4` compares them.

## What the live games showed (why v4 lost)

1. **The gap is the stores, not the selling.** In live games, a store's profit follows its *expected population*,
   which is the sum over its zones of pop / stores in that zone. Two-zone stores (230–330 expected customers)
   made 1.0–1.45M, and one-zone stores (118–194) made 0.4–0.8M. **Every top-6 team owned one two-zone store.**
   Wildcard2 owned two one-zone stores (best 0.82M). Price per unit (30–33), unit cost (18–19) and fulfilment were
   about the same for every team.
2. **v4 bid on the wrong stores.** Its "a better store later" cost was bigger than the value of almost every store, so its
   ceiling was negative for all the big stores (round log: `ceil -837474` …). From round 9 its "must win" guard fired
   (it assumed every rival fills both slots, but 9 of 40 stores went unsold). With the learned "cover" (36–57k),
   it then paid **74k and 54k for one-zone stores nobody else bid on**, while four two-zone stores went unsold or went for 2–9k.
3. **Rating.** From tick ~200 our price sat 1–3 above the zone average, so our rating lagged
   (3.5 vs 4.0+ for rivals at tick 300) and our share of customers fell with it.

## What v5 changes

- **Tiered auction** (`agent/auction/tiered.go`, used when stores <= 1.1 x team slots, as in practice/live):
  - store value = expected population (owned rivals count 1, unsold stores 0, pending ones by the chance they sell),
    reduced when the shelf can't hold 1.5 ticks of sales;
  - **big stores** (top 20%): one last-second shot of most of our cash (at least 85% of the budget, keeping 3% for
    a second store) until we own one;
  - **every other store**: a small last-second bid of at most 6% of the starting cash, scaled by the store's value,
    and only if it leaves a slot for a big store. This is the "bid a little in the last second on a promising
    outpost nobody bids on" rule. Weak stores (bottom 30%) are skipped;
  - the must-win guard fires only when the storeless rivals could really take all the remaining stores;
  - on store-rich maps (more than 1.1 stores per slot) it falls back to v4's value bidding, which wins there.
- **Rating guard** (`twinbot.ratingGuard`): until the last 12% of the game, the price stays at or below 0.97 x the zone average
  (1.07 x once the rating is at max). It never goes below cost + 5% or below the price that clears the shelf.

## Simulator results (paired, same seeds; t >= 2 is real)

| test | v5 vs v4 |
|---|---|
| normal field, practice maps | +44% (t=5.9), +17% (t=2.2), +45% (t=7.1) |
| strong field (v32, leader, midpack) | +28% (t=3.6), +25% (t=3.2), +19% (t=3.0) |
| low-price field like game 20 (midlow) | +29% (t=3.8), +16% (t=1.8) |
| other maps (competition, glut, hubs, default, spread) | +7.8% (t=1.2), glut/competition neutral |
| v5 vs v3.2, normal field | +66% (t=9.2) |
| rating guard alone | +0.7% to +2.7% (t≤1.4: small, never negative) |

Parameter checks: BigQ 0.8 vs 0.75 is +4% (t=2.1). BigFloor 0.7–1.0 and SmallFrac 0.03–0.1 make little difference.

---

# SpiceRush bot (v4)

Built from v3.2. Same live client, same command line, standard library only (Go 1.22+).

```bash
cd bot_v4
go build -o spicerush-bot ./cmd/bot
./spicerush-bot --server http://SERVER:8080 --api-key YOUR_KEY --ticks 500 --memory memory.json --log round.jsonl
```

- `--legacy`: play exactly like v3.2 (every v4 change off). This is the emergency fallback; no rebuild needed.
- `--params params.best.json` (v4 defaults) or `--params params.legacy.json` (v3.2 values). Unlisted fields keep the defaults.
- `--print-params [--legacy] [--params f]`: show the effective parameters and exit.
- Everything else works as in v3.2 (`--memory`, `--dpc`, `--k`, `--safe`).

## What the recorded games showed (game 12 and game 13, 20 teams, 500 ticks)

| Finding | Evidence |
|---|---|
| Stores are worth far more than anyone can pay | Every owned store made about 0.4–2.0M profit, but no store sold above 91k (cash is 100k). The auction is a fight over **cash**, not value. |
| Leaders keep very little cash back | The Diana bots paid 88–91k for the biggest two-zone store and kept about 8.6k, then took a cheap second store late (534–3,777). |
| Free stores go unclaimed | Game 13: 4 stores (pop 376–507, each worth about 0.5M) went **unsold**, and 4 teams finished with one store. Game 12: a pop-799 two-zone store went unsold. |
| Late-auction bargains | Pop-1,133 two-zone store for 15.5k in round 36; pop-1,172 for 21.5k in round 39. |
| Leaders' price path | Scarcity price (58–64) while stock is short, about 27–28 (0.43·R) mid-game to build rating, then rising to about 41 ≈ (R+c)/2 by the end. |
| Supply cost is a big lever | Leaders' average offer was 18.8; others 19.3–21.6. One point of unit cost ≈ 150–200k score. |

## The v4 changes (each behind a parameter, each A/B tested)

Measured with `cmd/sim` (see below), paired seeds, v4 in the test seat vs v3.2.

1. **Lean working-capital reserve** (`Auction.ReserveCap = 0.1`). v3.2 kept `8 ticks × sales × price × (stores+1)` back. That capped its bid for a big store at about 55–78k while the winners bid 88–91k, and after one win it often had no budget left for a second store. v4 caps the reserve at 10% of the starting balance. **Main gain: +17–18%.**
2. **Shot floor** (`Auction.ShotFloor = 0.4`). The late shot bids at least 40% of the round's ceiling instead of only "high bid + cover", so last-second snipers don't take the store for +1. Tested values: 1.0 overpays in uncontested rounds (+0.5%); 0.3–0.5 gives +2.4–2.7%.
3. **Keep the cheap drill slot** (`Supply.KeepSlot`, `Supply.RenewBump = 2`). The capacity our own expiring or cancelled contract frees is credited to our renewal at the same drill. The renewal goes in queued at +2 over list, so it activates before rivals queued at list. About +1%.
4. **Market-cost valuation** (`Auction.MarketCost`). Only active when the market is distorted: the drill that clears demand is 25% or more above the cheapest, or the drills can't supply 90% of demand. Stores are then valued at the clearing price, scaled by the supply share. Spread-price map: −63% → +54% vs v3.2. Normal maps are untouched.

### Results (v4 vs v3.2, same seeds)

| Field | Maps | Score | Rank | Win rate |
|---|---|---|---|---|
| Recorded-game-like field (leaders, midpack, 2× v3.2, zoo) | practice-base, practice-fixed | +14.0% (t=2.8), +7.7% on a second seed set | 4.5 → 3.1 | 22% → 38% |
| Strong field (6× v3.2, 7 leaders, 7 midpack) | practice maps | +17.5% / +24.3% (two seed sets, t≈2.2–2.7) | 9.5 → 6.8 | 9% → 25% (28% → 50% on the second set) |
| All map types | competition, default, glut, hubs, spread, drought | +19.1% (t=2.5) | | |

### Tried and rejected (the sim said no)

- **Price-path search** (invest-then-harvest ramps in the pricing rollout): −38%. The rollout assumes unlimited supply and rivals who don't react, so it priced at cost for 100+ ticks. Even with discounting it was at best −0.2%. **v3.2's pricing already climbs from about 30 to 41 over the game, which is close to the leaders' shape.** It is not linear, and it was not the weak point.
- **Cheap-drill probes** (small queued orders at a full cheap drill): −1% to −6%.
- Longer contracts (`DurCap` 50), a bigger stock buffer, a lower reserve (0.05/0.07): no significant change.

## Known weaknesses

- **Severe supply shortage** (the `drought` test map, 15% capacity): v3.2 and v4 both burn their cash, because queued contracts are cancelled repeatedly at a 20% penalty. The real practice maps have ample capacity.
- In a field of identical v4 copies, all bid exactly `cash − 10k`; equal bids are rejected, so clones tie and lose to each other. This doesn't apply against other teams.
- **Not yet run against the real server.** The live code is unchanged from v3.2; only decision parameters changed. Before the competition, run one local game (below).

## Simulator: test changes in seconds instead of 15-minute live games

`sim/` plays a full game in-process on the twin world: a sequential auction with a 250 ms broadcast lag, per-team latency and the bid cooldown, then 500 ticks with the exact server rules. `sim/maps/practice-*.json` are the two recorded practice maps. `agent/zoo/leaders.go` adds the `leader` (Diana-like) and `midpack` opponents.

```bash
go run ./cmd/sim -games 12 -a v4 -b v32                                 # v4 vs v3.2, paired
go run ./cmd/sim -a v4 -aj '{"Auction":{"ShotFloor":0.6}}' -b v4        # one parameter vs current
go run ./cmd/sim -dump -maps practice-base                              # full table: price, unit cost, drills bought
go run ./cmd/sim -field "v32*6,leader*7,midpack*7" -a v4 -b v32         # strong field
```

Read `A-B ± se (t=…)`: |t| ≥ 2 is a real effect; below that, run more games.

## Live smoke test before the competition

```bash
cd game-server && mvn spring-boot:run "-Dspring-boot.run.profiles=local"      # needs JAVA_HOME
cd bot_v4 && ./spicerush-bot --api-key alpha-key-0000000100000000000000 --ticks 50 --log v4.jsonl
cd bot_v3.2 && ./spicerush-bot --api-key beta-key-00000000200000000000000 --ticks 50
# Player Console -> Organizer controls -> Start default game
```

In `v4.jsonl`, check `bid_sent` amounts near the ceiling, `action` submits with offer list+2 on renewals, and a final score above v3.2's.

## Local arena (session 2026-12-06)

Local games on the repo's server (map R01 Classic, 20 houses, game-20 settings), see
`../arena_runs/` for each game's results, logs and report.

Changes after arena game 1 (v5 2nd/20 with 3.39M, Ref v4 4th with 2.98M):
- **Auction log fix:** `tiered` rows now carry the decision in `decision` (they used `kind`, which overwrote the row type).
- **Big-store cap kept at 87k.** Raising it to ~90k (SecondKeep 0, ReserveCap 0.05/0.07) was clearly worse:
  −18% to −29% (t up to −5). Too little cash is left for the first contracts. A lower cap (84k) is neutral.
- **End-of-game stock not changed:** the leftover stock is valued at the cheapest list price, so it cost about 1.6k (0.05% of the score).
- **Personas fixed** (`agent/zoo`): simple personas no longer order from full drills, they cancel queued orders after 3 ticks and
  their contracts are at least 12 ticks long (short contracts on low cash spiralled into bankruptcy). The late sniper keeps 11k after a store.
  New `grabber` persona = the cheap-store teams of game 20 (small bids, midlow pricing).
- **Sim map `r01-classic`** rebuilt from the arena lobby.
- **Open question:** in a field of `leader*8,grabber*7,supplyhog,midlow,midpack`, v5 is −9.6% vs v4 (t=−3.0),
  while it wins clearly in the other fields. In that field, v4 buys two medium stores cheaply. The sim's leader pays ~28 per unit
  against 18.4 for the real Dianas, so this field is weaker than the real one. Arena game 2 is the check on the real server.

## Store choice from real games 12/13/20/67 (2026-12-06, after game 67)

Average profit (revenue − spice at 19.5 per unit) and price paid, by store rank (expected population):

| rank | 1–3 | 4–6 | 7–9 | 10–13 | 14–17 | 18–22 | 23–30 | 31–40 |
|---|---|---|---|---|---|---|---|---|
| profit | 1.56M | 1.11M | 1.23M | 1.01M | 0.66M | 0.65M | 0.62M | 0.51M |
| price | 76k | 68k | 62k | 54k | 26k | 18k | 14k | 13k |

- A top-13 store is worth ~10× its extra price, so the 87k big shot is right. The real step is between the top 3 and the rest.
- The sales predictor is expected population counting only owned stores (corr 0.82); shelf matters little (0.50).
- **BigQ 0.8 → 0.9** (big shot only on the top ~4 stores): +4% to +12% in every field (t 2.0–3.4) and +3.4% on other maps.
  v5 vs v4 in the grabber field goes from −9.6% (t=−3) to −2.8% (t=−1); in the normal field it's +45% (t=7.1).
- Tested and left off or neutral: a wider big class (BigQ 0.68/0.72: −5% to −10%); a mid-store tier
  (MidQ/MidFrac: ±1%); the rival-cash cap (RivalCap, on: never pays more than the richest rival with a free slot + 1).
  It almost never binds, because real games always have teams holding 100k until the last rounds.
- `--log` now defaults to `round.jsonl`, so every game leaves a decision log.
