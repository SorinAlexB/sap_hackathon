# Round-3 results (plan: docs/superpowers/plans/2026-12-05-spicerush-bot-round3.md)

## Task 1 — loss and statistics gate

- `bot/eval`: loss = growth (−mean log(W/W_default)) + 1.0 × hinge (mean max(0, 1 − clip(W/W_best_rival, 0.5, 2)))
  + 0.5 × CVaR of the worst 10%; any game without a store disqualifies. Paired bootstrap p-values,
  Benjamini–Hochberg at FDR 0.10, power analysis, adoption gate (`eval.Decide`). `tourney --compare` prints both losses
  and `VERDICT: adopt|reject`. Sanity: identical parameters → `reject (no effect)`.
- Power analysis (64 paired games, competition map, 500 ticks, DurCap 50 vs 40): SD of paired relative difference
  **2.85%** → games per cell for 80% power at α = 0.05: **1% effect 64, 2% effect 16, 5% effect 3**.
  Rule for this round: at least 16 paired games per cell; 64 when the expected effect is about 1%.

## Task 3 — portfolio store selection

- The plan's premise was tested first and **was wrong**: today's valuer already ranks a separate uncrowded store far
  above a second store in our crowded zone (1.24M vs 0.80M; `TestPrefersSeparateUncrowdedStore` passes as is).
- The real 20-team loss came from the auction: (1) round 1, store 56 (our top valuation, 1.62M): we bid 54,682 with a
  ceiling of 78,720 and lost to a later bid of 57,417 (no late-jump data yet, cover = 5% of the ceiling); (2) after
  paying 61,406 for store 13, the budget left for a second store was ~2k, so the winner's second store (27,560) was out
  of reach and we bought a cheap store in our own zone. The round-1 margin is addressed by `--memory` (round 2+ starts
  with the observed jumps); budget planning is Task 4.
- Implemented `CrowdQ` and `OverlapPenalty` anyway and gated them (16 games × 12 cells, 500 ticks): CrowdQ 1.2 reject
  (2 cells significantly worse), CrowdQ 1.5 reject, OverlapPenalty 0.25 / 0.5 reject; all raise the tail loss (CVaR).
  **Both stay off (defaults 0 / 1).**

## Task 7 — network latency rehearsal

`--chaos-latency MS --chaos-jitter MS` delay every request. Real server, 500 ticks, 150 ms ± 50 ms on every request,
twin vs economist, sniper, latesniper: **1st, 5,855,485** vs 2,610,678; both bids accepted (no expired round), 500 plans.
The bot's clock measures round trips including the added delay, so its shot moves earlier automatically.

## Task 4 — budget pacing and rival-budget depletion

- `PacingRate` (first of two purchases keeps a share of the expected second-store price in hand): 0.2 and 0.5 both
  **rejected** — 12–14.5% worse against late snipers on competition and glut (they take the first stores).
- `Depletion` (simulated rival purchases spend that rival's cash, so later stores get cheaper): with 16 games per cell
  promising but not significant; with **64 paired games per cell** (power analysis): **adopted** — growth +5.1%, overall
  loss lower, 7 of 9 cells significantly better after Benjamini–Hochberg: glut mixed +20.7%, competition mixed +16.1%,
  glut snipers +7.7%, default snipers +5.0%, competition snipers +4.4%, competition smart +2.3%, default smart +1.8%.
  No game without a store.

## Task 2 — CMA-ES (separable, common random numbers, racing)

25 generations × 12 candidates on competition, default, famine, spread, glut × mixed/smart/snipers at 500 ticks
(`results/round3_cma.txt`). In-sample, the best generation beat the defaults by 0.09 loss. **Held-out gate** (seeds
13000, maps bigzone/tinyshelves/drought/competition, 32 games × 12 cells), depletion added to both:
best candidate: growth +1.5% but CVaR 0.09 → **reject** (2 of 12 cells better); CMA mean: growth +1.0%, CVaR 0.09 →
**reject** (1 of 12). The in-sample gain was mostly selection luck (winner's curse); defaults kept. The optimiser stays
available (`go run ./cmd/tune --opt cmaes`) and is used by the PSRO loop.

## Tasks 5–6 — league (empirical game) and PSRO

- `league0` (13 strategies: 11 zoo bots, twin, twin-safe; competition + default; 500 ticks): Nash mix = **pure twin**,
  exploitability 0 — within our pool, nothing beats a field of our bot (zoo payoffs 0.05–0.81, twin-safe 0.77, twin 0.905).
- PSRO with a CMA-ES best response against the Nash field:
  | Iteration | Best response's payoff vs the previous mix | New Nash mix |
  |---|---|---|
  | 1 | 1.559 (mix value 0.905) | br1 0.77, twin 0.23 |
  | 2 | 1.462 (mix value 1.095) | br2 0.39, br1 0.37, twin 0.24 |
  | 3 | 1.384 (mix value 1.225) | br3 0.71, br2 0.29 (twin 0) |
  The gains shrink (+56%, +34%, +13%): converging. Best responses lower the auction cash reserve (8 → ~4 ticks), take
  the late-jump cover at the maximum (CoverQ → 1), cap bids slightly lower (MaxFrac ~0.84) and outbid harder for cheap
  drills (GapOverbid ~0.45): against copies of itself, stores go to whoever can afford to outbid.
- **Selection gate** (held-out seeds 15000; competition, default, glut, famine × nash(league3), mixed, smart, snipers;
  16 games per cell): br1 growth +6.3% but CVaR 0.42 → reject; br2 growth +8.6% but a game without a store (famine) →
  reject; br3 → reject (3 games without a store, CVaR 3.5). **Shipped parameters: the defaults** (v2 + depletion).
- Lesson: the bot is exploitable by more aggressive copies of itself, but every such variant buys it with a much worse
  tail and a non-zero risk of ending without a store against strong fields. In famine against the Nash mix even the
  defaults miss a store in 4/16 games (8 strong teams, 6 stores: structural).

## Task 8 — final gate (v3 = v2 + rival-budget depletion)

- v3 vs v2, paired, 500 ticks, fresh seeds 17000, 9 maps × mixed/smart/snipers, 16 games each: loss **0.011 vs 0.146**;
  v2 significantly worse on competition mixed (−9.9%) and smart (−2.2%). v3 wins: mixed 136/144, smart 139/144,
  snipers 138/144; **0 games without a store**. At 50 and 1800 ticks: 98–107 wins of 108 per field, 0 without a store.
- Live: cross-check at 500 ticks identical on all 499 ticks (8 teams); soak 5/5 clean, 1st in all 5;
  **20 teams on the 60-store map, 500 ticks: 1st with 6,888,382** vs 3,324,567 (v2-era bot: 2nd, 4.34M);
  0 stalls, 0 rejected requests.
- Shipped: `dist/spicerush-bot-v3.zip` (builds on the original base repo); in-depth PDF
  `docs/SpiceRush_Bot_Logic_and_Math_v3.pdf` (v2's kept as `_v2.pdf`).

## Live game 15 (organiser-style server, 13 teams, 26 stores, 100,000 each) — v3.1 finished 8th

- Cause: the round after our first win opened 3 ms after it closed; the bot planned it with the pre-auction
  100,000 and no store (results were applied asynchronously), so its must-win shot spent everything (24 left).
  No stock → scarcity prices 62–69 vs zone average ~40 → rating 3.0 → 1.7 by tick 60.
- Fix (v3.2): closed rounds update owner and cash at once; no planning while a round awaits its result; stale
  balance polls ignored; INSUFFICIENT_FUNDS reply corrects cash; auction re-plans when cash/stores change.
  Local 13-team rerun on the game-15 map: cash after the auction 49,612 (correct), no wasted bids.
- Opening supply: a tick-0 long contract to the cheapest drill was queued (every team orders there at tick 0),
  leaving a store empty. `EmptyCancel` (cancel a queued order after one tick when the store is empty) adopted:
  +0.0..+0.6% in all 6 cells (game15/competition/default × smart/mixed, 16 games), loss 0.0057 vs 0.0069 (not significant).
- Rejected: `ShareBudget` (split cash by expected sales: −1.0..+1.8%, worse tail), ReserveTicks 12 (−0.3..−4.5%),
  RivalWeight 1.5 (no effect).

## v3.3 — auction tuned against a field distilled from the live games (2026-12-06)

- Live 20-team durlea game (40 stores, 14 of them in two zones): v3.2 (Wildcard2) 10th. Its DNQ guard counted
  every rival slot as filled (40 stores = 20 x 2), went must-win in round 4 and bought the worst store on the map
  (one zone, pop 371) while 9 stores later sold for 1-8 and 2 stayed unsold. Two-zone stores earn ~2x.
- Distilled opponent `arena/real.go` (field `real`): our trading engine + the bidding seen in both live games
  (late snipes, premium stores at 45-90% of cash, ordinary ones cheap, partial participation). Reproduces the
  live outcome: v3.2 averages 7th, 0/8 wins on the live map.
- Random search (24 configs x 24 games) + held-out gate (64 paired games, fresh seeds): best = patient auction
  (DNQMargin 0, LaterW 1.072, Aggr 5.7, ReserveTicks 4.8, MaxFrac 0.99, MustWinEase 0.92, CoverQ 0.77,
  RhoPrior 0.53). Held out vs v3.2: game-15 map +25.2% (wins 22/64 vs 12/64), live map +36.8% (36/64 vs 6/64).
- Old fields (10 maps x mixed/smart/snipers, 16 games): famine +21..+32%, competition +6..+16%, bigzone/smart
  -7.5% (still 16/16 wins), duel/mixed -1.9%; no game without a store. Self-play: no store lost (famine's 2/8 are
  structural).
- Rejected: TierRho (two price ratios), LaterW < 1, ReserveTicks 8 with the new set, SlotW 0 with DNQMargin 0
  (guard effectively off: storeless games).
