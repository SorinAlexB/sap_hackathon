# SpiceRush Bot Round 3: Research-Driven Improvements Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Each task names the model to run it on.

**Goal:** Turn the v2 bot (97% wins vs our own test bots at 500 ticks) into one that is hard to beat by *unknown strong* teams: tune it against a loss that matches the competition's scoring, optimise with a modern noisy optimiser, choose stores as a portfolio, and train it against a game-theoretic (Nash) mix of opponents instead of our own zoo.

**Architecture:** Same layers as v2 (`twin` maths → `agent/*` decisions → `live` client; `sim` + `arena` + `cmd/*` for evaluation). New pieces: `bot/eval` (loss and statistics), a CMA-ES optimiser in `bot/cmd/tune`, `bot/league` + `bot/cmd/league` (empirical game-theoretic analysis / PSRO), a portfolio term and a learned budget price in `agent/auction`, and a latency injector in `live/chaos.go`. Every behaviour change is accepted only through the statistics gate of Task 1.

**Tech Stack:** Go 1.27 (module `spicerush`, standard library only — CMA-ES and Nash solvers are written by hand), Python 3 tools, local Java game server.

**Spec / research basis:** the previous conversation's research summary. Key sources:
- Empirical game-theoretic analysis and PSRO: Tuyls et al., *A Generalised Method for Empirical Game Theoretic Analysis* (arXiv 1803.06376); *Policy Space Response Oracles: A Survey* (arXiv 2403.02227); *EGTA survey* (arXiv 2403.04018).
- Noisy optimisation with common random numbers: RACE-CMA (arXiv 2604.05792); CMA-ES re-evaluation under noise (arXiv 2409.16757, 2405.11471); BO with CRN (Pearce, Poloczek, Branke).
- Budget-constrained sequential first-price auctions: Kobayashi & Alcobendas (NBER, opportunity-cost markdown); pacing / dual-variable bidding (arXiv 2210.07502, 2304.13477); sequential budgeted auctions (arXiv 1209.1698).
- Observed in our own real-server 20-team game (`results/round2.md`, Task 4): the bot lost on store choice (two stores sharing one crowded 6-store zone).

## Global Constraints

- Competition format: always **500 PLAYING ticks**; tests use `--ticks 500` unless a step says otherwise (regression also 50 and 1800).
- **No change may add a game without a store** (mixed, smart, snipers, nash fields: `DNQ 0`; self-play total at the structural minimum).
- Never edit `bot/twin/`, `game-server/`, `playbot/`.
- Adoption is decided only by the Task 1 gate (`eval.Decide`); every decision, accepted or rejected, is written to `results/round3.md` with its numbers.
- `cd bot && go vet ./... && go test ./... -race` green before every commit; commit trailer as given by the session.
- Simulator jobs that run while a live server game is running use `GOMAXPROCS=4`; every live run is wrapped in `caffeinate -i`; revert `game-server/logs/game-server.log` before committing.
- v2 stays reproducible: `dist/spicerush-bot-v2.zip` is never overwritten; the result of this plan ships as `dist/spicerush-bot-v3.zip`.

## Review Focus

1. **Overfitting to our own opponents or seeds.** Every tuned result must be re-checked on held-out seeds, held-out maps and the Nash field before adoption (Task 1 gate, Task 6).
2. **False discoveries from many A/B tests.** With ~30 comparisons per round, some "significant" results are luck; the gate applies Benjamini–Hochberg. Test in Task 1.
3. **Portfolio penalty making the bot timid.** Penalising a second store in a shared zone must never leave it with fewer stores than v2 against the same field. Test in Task 3.
4. **Learned budget price overspending early.** The pacing variable must never push cash below the working-capital reserve of owned stores. Test in Task 4.
5. **Network latency on the day.** The last-moment bid must still land before the deadline with 150 ms one-way latency and 50 ms jitter. Test in Task 7.

## Execution order and models

| Wave | Tasks | Model |
|---|---|---|
| 1 | T1 loss + statistics gate | Opus |
| 2 (parallel) | T2 CMA-ES optimiser · T3 portfolio store selection · T7 latency rehearsal | T2 Sonnet · T3 Opus · T7 Sonnet |
| 3 | T4 learned budget price + rival-budget depletion | Opus |
| 4 | T5 league (payoff table + Nash solver) | Opus |
| 5 | T6 PSRO loop: tune against the Nash mix, iterate | Opus (decisions) + Sonnet (runs) |
| 6 | T8 final gate, v3 zip, docs, PDFs | Sonnet |

---

### Task 1: Competition-shaped loss and the statistics gate

**Model:** Opus.

**Files:**
- Create: `bot/eval/loss.go`, `bot/eval/stats.go`, `bot/eval/eval_test.go`
- Modify: `bot/cmd/tourney/main.go` (`--compare` prints loss components and gate verdict), `bot/arena/arena.go:177` (`Score` stays; new code uses `eval`)

**Interfaces:**
- Produces:

```go
package eval
type Game struct{ W, WDefault, WBestRival int64; DNQ bool }      // one paired game
type LossParams struct{ Alpha, Beta, CVaRQ, ClipLo, ClipHi float64 } // defaults 1.0, 0.5, 0.10, 0.5, 2.0
func DefaultLossParams() LossParams
func Loss(games []Game, p LossParams) (total, growth, hinge, cvar float64, disqualified bool)
//   growth = -mean(log(W/WDefault));  hinge = mean(max(0, 1 - clip(W/WBestRival, ClipLo, ClipHi)))
//   cvar   = mean of the worst CVaRQ share of -log(W/WDefault);  total = growth + Alpha*hinge + Beta*cvar
//   disqualified = any DNQ
func PairedBootstrap(diff []float64, resamples int, seed int64) (mean, lo, hi, p float64) // p = two-sided bootstrap p-value
func BenjaminiHochberg(p []float64, q float64) []bool                                    // which tests survive at FDR q (0.10)
func GamesForPower(sd, effect, alpha, power float64) int                                 // paired normal approximation
type Cell struct{ Name string; Diff []float64; DNQB int }
type Verdict struct{ Adopt bool; Reason string; Significant []string }
func Decide(cells []Cell, neutralElsewhere bool) Verdict
//   Adopt iff: no cell has DNQB > 0; after BH (q=0.10) no cell is significantly negative; and either
//   >= half the cells are significantly positive, or (neutralElsewhere) the significant cells are positive
//   and all others have |mean| < 0.2%.
```

- [ ] **Step 1: Failing tests**

```go
func TestLossComponents(t *testing.T)
// games {W:110,Def:100,Best:100}, {W:90,Def:100,Best:120}: growth = -mean(log 1.1, log 0.9) ≈ +0.0050;
// hinge = mean(0, 1-0.75) = 0.125; cvar(q=0.5) = -log 0.9 ≈ 0.1054; disqualified false.
func TestLossDisqualifiesOnDNQ(t *testing.T)            // any DNQ -> disqualified true
func TestHingeClipsDegenerateRatios(t *testing.T)       // W/Best = 1000 contributes as 2.0 (no explosion)
func TestBenjaminiHochberg(t *testing.T)                // p = {0.001, 0.02, 0.04, 0.3}, q=0.10 -> {true, true, true, false}
func TestGamesForPower(t *testing.T)                    // sd 0.05, effect 0.01, alpha .05, power .8 -> 197 (±2)
func TestDecideRejectsLuckyCell(t *testing.T)           // 30 null cells + 1 cell p=0.03 -> Adopt false after BH
```

- [ ] **Step 2: Run — FAIL (`undefined: eval.Loss`); implement; run — PASS**

Run: `cd bot && go test ./eval -v`

- [ ] **Step 3: Gate in tourney**

`--compare` additionally prints, per run: `loss A`, `loss B`, the three components, the BH-corrected significant cells and `VERDICT: adopt|reject (<reason>)`. Test: run `--compare` with an alt file equal to the defaults → `VERDICT: reject (no effect)`.

- [ ] **Step 4: Power analysis for this project**

Run 64 paired games of defaults vs defaults (different seed sets) at 500 ticks on the competition map; take the SD of the paired relative difference; record in `results/round3.md` how many games are needed to detect a 1% and a 2% effect (`GamesForPower`). Use that number in every later A/B.

- [ ] **Step 5: Commit** (`feat(eval): competition-shaped loss, bootstrap p-values, BH correction, power, adoption gate`)

### Task 2: CMA-ES optimiser with common random numbers

**Model:** Sonnet (the algorithm is fully specified below).

**Files:**
- Create: `bot/cmd/tune/cmaes.go`, `bot/cmd/tune/cmaes_test.go`
- Modify: `bot/cmd/tune/main.go` (flag `--opt halving|cmaes`, default `cmaes`; objective = `eval.Loss`)

**Interfaces:**
- Consumes: `eval.Loss`, `eval.Game`, `arena.Play`.
- Produces: `func encode(p twinbot.Params) []float64`, `func decode(x []float64) twinbot.Params` (each tuned parameter mapped to [0,1] by its range from `sample()` in `main.go:31`; integers rounded on decode), and

```go
type CMA struct{ /* diagonal (sep-)CMA-ES */ }
func NewCMA(x0 []float64, sigma float64, lambda int, seed int64) *CMA
func (c *CMA) Ask() [][]float64          // lambda candidates, clipped to [0,1]
func (c *CMA) Tell(xs [][]float64, losses []float64)
func (c *CMA) Mean() []float64
```

Algorithm (separable CMA-ES, Ros & Hansen 2008; diagonal covariance keeps it stdlib-only): weights w_i ∝ log(μ+½) − log(i), μ = λ/2; mean update m ← Σ w_i x_(i); cumulative step-size adaptation with c_σ = (μ_eff+2)/(n+μ_eff+5), d_σ = 1 + c_σ + 2·max(0, √((μ_eff−1)/(n+1)) − 1); diagonal covariance update with rank-one and rank-μ terms, c_1 = 2/((n+1.3)²+μ_eff), c_μ = min(1−c_1, 2(μ_eff−2+1/μ_eff)/((n+2)²+μ_eff)), learning rates multiplied by (n+2)/3 for the separable variant. **Common random numbers:** every candidate of one generation is evaluated on the same game set (same seeds, maps, fields); **racing** (RACE-CMA): evaluate all candidates on 8 games, drop the worst half, evaluate the rest on 16 more.

- [ ] **Step 1: Failing test** — `TestCMAMinimisesSphere`: minimise Σ(x_i − 0.3)² in 10 dims from x0 = 0.5, σ = 0.2, λ = 12, 200 generations → distance to optimum < 1e-3. `TestCMAHandlesNoise`: same with additive N(0, 0.01) noise → < 0.05.
- [ ] **Step 2: Implement; run — PASS** (`go test ./cmd/tune -run CMA -v`)
- [ ] **Step 3: Tune** — `go run ./cmd/tune --opt cmaes --maps ../maps --ticks 500 --fields mixed,smart,snipers --generations 25 --lambda 12 --out /tmp/cma.json`; log the best loss per generation to `results/round3_cma.csv`.
- [ ] **Step 4: Gate** — `tourney --compare /tmp/cma.json` on held-out seeds (seed 9000) and held-out maps (bigzone, tinyshelves, glut) → adopt only on `VERDICT: adopt`.
- [ ] **Step 5: Commit** (`feat(tune): separable CMA-ES with common random numbers and racing`)

### Task 3: Portfolio-aware store selection (Review Focus 3)

**Model:** Opus.

**Files:**
- Modify: `bot/agent/auction/auction.go` (`Valuer.Profit` at line 150; `perTick` at line 89; `Params`)
- Create: `bot/sim/testdata/c20_round.json` (the 60-store competition map, ownership and auction order of the real 20-team game, from `/tmp/c20` logs or regenerated with `tools/liverun.py --teams 20 --map competition`)
- Test: `bot/agent/policies_test.go`, `bot/agent/twinbot/twinbot_test.go`

**Interfaces:**
- Produces: `auction.Params.OverlapPenalty float64` (default from Step 4), `auction.Params.CrowdQ float64` (default from Step 4).

Rules:
1. **Concentration penalty.** For a second store, `value = Pi(pair) − Pi(first) − OverlapPenalty × Pi(second alone) × shared` where `shared` = share of the second store's population that lies in zones of the first store. (Cannibalisation is already in `Pi(pair) − Pi(first)`; this adds a variance/concentration term — two stores in one zone are one correlated bet.)
2. **Crowding.** The probability that a not-yet-auctioned neighbour is owned uses `q = clamp(CrowdQ × open slots / stores left, 0, 1)` instead of `open slots / stores left`; CrowdQ > 1 values crowded zones more cautiously.

- [ ] **Step 1: Failing test — reproduce the real game's choice**

```go
func TestPrefersSeparateUncrowdedStore(t *testing.T)
// world: our first store in a 6-store zone of 363 people; candidates: (a) another store in the same
// zone (263+363 split), (b) a store in two 4-store zones of 287 and 500 people. With default
// OverlapPenalty/CrowdQ the valuer must rank (b) above (a).
```

- [ ] **Step 2: Run — FAIL with today's valuer; implement; run — PASS**
- [ ] **Step 3: Guard** — `TestPortfolioNeverFewerStores`: 1 twin vs 19 mixed opponents, competition map, 40 seeds: average stores owned ≥ v2's on the same seeds.
- [ ] **Step 4: Tune and gate** — grid `OverlapPenalty ∈ {0, 0.25, 0.5}` × `CrowdQ ∈ {1, 1.2, 1.5}` on competition, glut, bigzone, default at 500 ticks (fields smart, snipers, mixed) with the Task 1 gate; adopt the best combination that passes.
- [ ] **Step 5: Live check** — `caffeinate -i python3 tools/liverun.py --bots twin --teams 20 --map competition --ticks 500 --tick-ms 500 --round-seconds 1 --out /tmp/c20b` → record rank and both stores' zones in `results/round3.md`.
- [ ] **Step 6: Commit** (`feat(auction): portfolio-aware store selection`)

### Task 4: Learned budget price and rival-budget depletion (Review Focus 4)

**Model:** Opus.

**Files:**
- Modify: `bot/agent/auction/auction.go` (`prepare`, `laterSurplus` at line 227, `learn`; `Params`)
- Test: `bot/agent/policies_test.go`

**Interfaces:**
- Produces: `auction.Params.PacingRate float64` (0 = off), `auction.Params.Depletion bool`.

Rules:
1. **Pacing (dual variable for the budget).** Keep λ ≥ 0, start 0. After each closed round, `λ ← max(0, λ + PacingRate × (spent_so_far/target_spend_so_far − 1))`, where target spend follows the budget-clearing reference prices of the rounds seen. Bid ceilings become `ceiling / (1 + λ)` (the opportunity-cost markdown of Kobayashi & Alcobendas).
2. **Rival depletion.** In `laterSurplus`, a rival's future bidding power is its cash minus its expected spend on its remaining slots (`rho × ref` of its likely targets), so the expected price of later stores falls when rivals have spent heavily.
3. Hard floor: no bid may leave cash below `Σ reserve(owned stores)`.

- [ ] **Step 1: Failing tests** — `TestPacingRaisesShadeWhenOverspending` (spend 2× target over 5 rounds → λ > 0, next ceiling lower); `TestPacingNeverBreaksReserve` (Review Focus 4: 200 random auction views → cash after any bid ≥ reserve); `TestDepletedRivalsLowerLaterPrices` (rivals at 10% cash → laterSurplus higher than at 100%).
- [ ] **Step 2: Implement; run — PASS**
- [ ] **Step 3: Gate** — A/B `PacingRate ∈ {0.05, 0.2}`, `Depletion` on/off, at 500 ticks, fields mixed/smart/snipers, Task 1 gate.
- [ ] **Step 4: Commit** (`feat(auction): budget pacing and rival-budget depletion`)

### Task 5: League — empirical payoff table and Nash solver

**Model:** Opus.

**Files:**
- Create: `bot/league/league.go`, `bot/league/nash.go`, `bot/league/league_test.go`, `bot/cmd/league/main.go`
- Modify: `bot/arena/arena.go` (field `nash`: opponents drawn per seat from a mixture)

**Interfaces:**
- Produces:

```go
package league
type Strategy struct{ Name string; Make func(seed int64) agent.Agent }
// Payoff estimates the empirical game: entry [i][j] = mean relative net worth of strategy i when the
// rest of the field is drawn from strategy j (games on the given maps/seeds; symmetric N-player
// game reduced to "one vs field" as in Tuyls et al.).
func Payoff(pool []Strategy, maps []sim.MapSpec, ticks, games int, seed int64) [][]float64
func Nash(payoff [][]float64, iters int) []float64   // replicator dynamics / fictitious play; returns mixture
func Exploitability(payoff [][]float64, mix []float64) float64 // best-response gain against mix (0 = Nash)
func SampleMixture(mix []float64, pool []Strategy, rng *rand.Rand) Strategy
```

`arena` field `nash`: each non-candidate seat draws a strategy from `Job.Mixture` (pool + weights).

- [ ] **Step 1: Failing tests** — `TestNashRockPaperScissors` (payoff RPS → mixture (1/3,1/3,1/3) ±0.02, exploitability < 0.01); `TestNashDominatedStrategy` (a strictly dominated strategy gets weight < 0.01); `TestNashFieldDrawsFromMixture` (mixture {economist: 1} → every opponent seat is an economist).
- [ ] **Step 2: Implement; run — PASS**
- [ ] **Step 3: First empirical game** — pool = 11 zoo opponents + `twin(v2 defaults)` + `twin(--safe)`; `go run ./cmd/league --maps competition,default,famine --ticks 500 --games 8 --out results/league0.json` → payoff table, Nash mixture, exploitability. Record which strategies carry weight.
- [ ] **Step 4: Commit** (`feat(league): empirical game, Nash mixture, nash field`)

### Task 6: PSRO loop — tune against the Nash mix (Review Focus 1)

**Model:** Opus decides; Sonnet runs.

**Files:**
- Modify: `bot/cmd/league/main.go` (subcommand `psro`), `bot/cmd/tune/main.go` (`--fields nash --mixture results/leagueK.json`)
- Create: `results/round3_psro.md`

Loop (3 iterations, PSRO with a Nash meta-solver):
1. `tune --opt cmaes --fields nash --mixture results/leagueK.json` → best response `twin_K+1` (params file).
2. Add `twin_K+1` to the pool; recompute payoff table and Nash mixture → `results/leagueK+1.json`.
3. Stop when the new best response gains < 1% against the mixture (exploitability converged) or after 3 iterations.

- [ ] **Step 1: Run iteration 0→1, 1→2, 2→3**; per iteration record exploitability, mixture weights, and the best response's gain.
- [ ] **Step 2: Choose the shipped parameters** — the twin with the lowest Task 1 loss on the **union** of fields {nash (final mixture), mixed, smart, snipers} on held-out seeds; must pass the Task 1 gate against v2 defaults.
- [ ] **Step 3: Write `params.best.json` and `twinbot.DefaultParams()`; commit** (`tune: PSRO-robust parameters`)

### Task 7: Network latency rehearsal (Review Focus 5)

**Model:** Sonnet.

**Files:**
- Modify: `bot/live/chaos.go` (fields `LatencyMs`, `JitterMs`: sleep before sending every request), `bot/cmd/bot/main.go` (flags `--chaos-latency`, `--chaos-jitter`), `tools/liverun.py` (passes `--extra` already)
- Test: `bot/live/live_test.go`

- [ ] **Step 1: Failing test** — `TestChaosAddsLatency`: with LatencyMs 150, a request to a local test server takes ≥ 150 ms; with 0 it does not.
- [ ] **Step 2: Implement; PASS**
- [ ] **Step 3: Live** — `caffeinate -i python3 tools/liverun.py --bots twin,economist,sniper,latesniper --ticks 500 --tick-ms 500 --round-seconds 2 --extra "--chaos-latency 150 --chaos-jitter 50" --out /tmp/lat`. Expected: in `0-twin.jsonl` every `bid_sent` row has no `ROUND_EXPIRED` error; the bot wins ≥ 1 store; `plan` rows continue every tick.
- [ ] **Step 4: If bids expire,** raise `Clock.Margin` (live/clock.go) until they don't and record the value; commit (`test(live): latency rehearsal`).

### Task 8: Final gate, v3 zip, documents

**Model:** Sonnet.

**Files:** `results/round3.md`, `SONNET_HANDOFF.md`, `docs/RUNBOOK.md`, `tools/make_logic_pdf.py` (new sections: loss function, CMA-ES, PSRO/Nash, portfolio, pacing), `tools/make_strategy_pdf.py`, `README_BOT.md`, `dist/spicerush-bot-v3.zip`.

- [ ] **Step 1: Regression** — `go run ./cmd/tourney --maps ../maps --fields mixed,smart,snipers,nash,self --games 12 --ticks 50,500,1800 --seed 11000 --out ../results/final3.csv`. Expected: DNQ 0 on all non-self fields; at 500 ticks the Task 1 loss of v3 < v2 on every field (paired against v2 params on the same seeds).
- [ ] **Step 2: Live gates** — cross-check at 500 ticks (`CROSSCHECK PASS`), soak 5 games (`SOAK PASS: 5/5`), 20-team competition-map game (record rank).
- [ ] **Step 3: Build `dist/spicerush-bot-v3.zip`** exactly like v2 (packages from `go list -deps ./cmd/bot`, no tests, `go.mod`, `params.best.json`, `README.md`); verify it builds on `git archive cabbd39`. Do not touch v1/v2 zips.
- [ ] **Step 4: Regenerate both PDFs with the new sections and numbers; update docs; commit** (`round 3 done: v3`)

---

## Expected outcome

| Area | v2 | Target v3 |
|---|---|---|
| Tuning objective | log growth vs defaults | growth + hinge vs best rival + CVaR tail, DNQ hard constraint |
| Optimiser | random search + halving | separable CMA-ES with common random numbers and racing |
| Statistics | bootstrap CI per cell | + BH false-discovery control, power-sized samples, adoption gate |
| Store choice | profit + cannibalisation | + concentration penalty and crowding (fixes the real 20-team loss) |
| Auction budget | fixed reserve | learned pacing price + rival-budget depletion |
| Opponents | our zoo | Nash mixture of an empirical game, PSRO best responses (robust to unknown strong teams) |
| Network | localhost only | rehearsed at 150 ms ± 50 ms |
