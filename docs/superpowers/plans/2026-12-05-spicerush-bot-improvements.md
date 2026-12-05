# SpiceRush Bot Improvements ("Round 2") Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Each task names the model to run it on.

**Goal:** Make the existing winner bot stronger for the announced competition format (always 500 PLAYING ticks, variable wall-clock speed) and against real opponents the simulator does not yet model, without ever increasing the chance of ending a round without a store.

**Architecture:** No rewrite. Every change lands in the existing packages (`bot/agent/...` decisions, `bot/live` server connection, `bot/agent/zoo` + `bot/arena` test opponents) and is accepted only through a paired A/B test on identical seeds (`bot/cmd/tourney --compare`) plus the existing real-server gates (`tools/crosscheck.py`, `tools/soak.py`). The final gate rebuilds the bot-only zip.

**Tech Stack:** Go 1.27 (module `spicerush`, stdlib only), Python 3 tools, local Java game server (JDK 25, `mvn spring-boot:run -Dspring-boot.run.profiles=local`).

**Spec:** this file plus `SONNET_HANDOFF.md` (code map, verified facts, known weak spots) and `docs/superpowers/plans/2026-12-05-spicerush-winner-bot.md` (original plan). The announcement driving this plan: *a round is always 500 ticks; a round may take ~10 s or ~15 s of wall-clock time because of server delay.*

## Global Constraints

- `--ticks 500` everywhere a game length is needed. Test lengths for acceptance: 500 (primary), 50 and 1800 (regression only).
- **No change may add a game without a store.** Every A/B must report `DNQ(B) 0` on mixed and smart fields; self-play no-store count must not rise above the A side.
- A change is kept only if its paired A/B on 500 ticks shows a mean net-worth gain whose 95% bootstrap interval lies above 0 on at least half the cells and below 0 on none. Otherwise revert it and record the result in `results/round2.md`.
- Never edit `bot/twin/` (it is verified identical to the server). Never edit `game-server/` or `playbot/`.
- `cd bot && go vet ./... && go test ./... -race` green before every commit. Commit trailer as given by the session.
- Keep the Mac awake for every live run (`caffeinate -i`), and revert `game-server/logs/game-server.log` before committing.
- Live server: `export JAVA_HOME=/opt/homebrew/opt/openjdk@25 PATH=/opt/homebrew/opt/openjdk@25/bin:$PATH`, admin secret `changeme-local`.

## Review Focus

1. **Ticks faster than one decision.** If a tick arrives every 20–30 ms, plans must not pile up or act on stale state; the bot must skip to the newest tick, never place duplicate orders, and never block on a network read inside the loop. Tests in Task 3.
2. **A sniper who bids after us every round.** The bot must still win stores at a sane price and must still never end without one. Tests in Task 2.
3. **Carrying data between rounds.** A state file from round 1 must never make round 2 worse when the map or field changes (stale or corrupt file → ignored). Tests in Task 6.
4. **Overbidding on drills** must never leave a store without stock because cash went into offers. Test in Task 5.
5. **20 teams on the 60-store competition map, 500 ticks, live.** No rejected-request storms (429), no stalls, replay identical. Test in Task 4.

## Execution order and models

| Wave | Tasks | Model |
|---|---|---|
| 1 (parallel) | T1 baseline + 500-tick tuning · T3 fast-tick safety | T1 Sonnet (runs) + Opus (decisions) · T3 Opus |
| 2 | T2 late-sniper opponent and auction defence | Opus |
| 3 (parallel) | T4 live 20-team 500-tick validation · T5 contested drill · T7 store shortage | T4 Sonnet · T5, T7 Opus |
| 4 | T6 between-round learning | Opus |
| 5 | T8 final gate, zip, docs | Sonnet |

---

### Task 1: Baseline and tuning at 500 ticks

**Model:** Sonnet runs the commands; Opus reads the results and decides.

**Files:**
- Modify: `tools/experiments.py` (add `--maps`/`--only` passthrough already exists; add experiment values below)
- Modify: `bot/cmd/tune/main.go:66` (default `--ticks` → `"500"`), `bot/cmd/tune/main.go:65` (default `--only` → `"competition,default,famine,glut,spread,tinyshelves"`)
- Modify: `bot/agent/supply/supply.go` (`DefaultParams` only, if the A/B says so)
- Create: `results/round2.md`

**Interfaces:**
- Produces: `results/baseline500.csv` (reference for every later A/B), possibly new defaults in `supply.DefaultParams()` / `pricing.DefaultParams()`, regenerated `bot/params.best.json`.

- [ ] **Step 1: Record the 500-tick baseline**

Run: `cd bot && go run ./cmd/tourney --maps ../maps --fields mixed,smart,self --games 16 --ticks 500 --seed 2000 --out ../results/baseline500.csv | tee ../results/baseline500.txt`
Expected: summary lines for 9 maps × 3 fields; `DNQ 0` on every mixed and smart line. Write the win counts per field into `results/round2.md` under "Baseline".

- [ ] **Step 2: Add 500-tick experiment values**

In `tools/experiments.py` `EXPERIMENTS`, set `("E6b", ..., ["Supply","DurCap"], [30, 50, 100])` and add `("E2b", "price re-optimisation period (A = 3)", ["Pricing","Every"], [1, 6])`, `("E2c", "price rollout horizon (A = 400)", ["Pricing","Horizon"], [150, 500])`.

- [ ] **Step 3: Run the experiments at 500 ticks**

Run: `python3 tools/experiments.py --games 16 --ticks 500 --out results/exp500`
Expected: `results/exp500/experiments.md` with 18 cells per value, no `failed` line.

- [ ] **Step 4: Run the tuner at 500 ticks**

Run: `cd bot && go run ./cmd/tune --maps ../maps --ticks 500 --configs 64 --games 16 --rounds 3 --out /tmp/tuned500.json`
Expected: final round table. Config 0 is the current defaults.

- [ ] **Step 5 (Opus): Decide**

Adopt a value only if it passes the Global Constraints rule. If the tuner's winner beats config 0 by more than 1% over 64 games, validate it on held-out seeds: `go run ./cmd/tourney --maps ../maps --fields mixed,smart --games 12 --ticks 500 --seed 9000 --compare /tmp/tuned500.json`; adopt only if the overall mean is positive with no cell significantly negative. Write each decision (value, mean gain, interval) into `results/round2.md`.

- [ ] **Step 6: Commit**

```bash
cd bot && go run ./cmd/tourney --print-defaults > params.best.json && go test ./... -race
git add tools/experiments.py bot/cmd/tune/main.go bot/agent results bot/params.best.json
git commit -m "tune: 500-tick baseline, experiments and defaults"
```

### Task 2: Late-sniper opponent and the auction defence

**Model:** Opus.

**Files:**
- Modify: `bot/agent/zoo/variants.go` (new `LateSniper`, register in `Names`/`ByName`)
- Modify: `bot/arena/arena.go` (new field `snipers`)
- Modify: `bot/agent/auction/auction.go` (new param `ShotLeadMs`; nothing else unless Step 5 says so)
- Test: `bot/agent/zoo/zoo_test.go`, `bot/agent/twinbot/twinbot_test.go`

**Interfaces:**
- Produces: `zoo.NewLateSniper(seed int64) *LateSniper` (name `"latesniper"`); arena field `"snipers"` = candidate + alternating latesniper/tierurgency/supplyhog; `auction.Params.ShotLeadMs int` (extra ms before `SafeMs` at which the normal shot fires; default 0 = current behaviour).

`LateSniper` rules: embeds `*Economist` for play (cash-aware `econTick`). In the auction it waits until `MsLeft <= snipeMs` (jittered 60–160 ms) and, if not leading and below its store cap, bids `HighBid + 1 + jitter(0.15) × HighBid`, provided that amount ≤ `0.6 × storeValue` and ≤ 90% of its cash. Give it the lowest latency in the arena (`LatencyMs` 10 for its seats) so its bid lands after the candidate's.

- [ ] **Step 1: Failing test — the sniper bids after the candidate**

```go
func TestLateSniperBidsAfterOurShot(t *testing.T) // in agent/twinbot/twinbot_test.go
// 1 twinbot vs 5 LateSnipers, default map, 50 ticks, seeds 1..20:
// assert sim.Result.Stats[me].BidRejects == 0, and that in at least one round a sniper outbid the
// candidate after its shot (ClosedRound.Winner != me while the candidate had bid in that round),
// and r.DNQ[me] == false in all 20 games.
```

- [ ] **Step 2: Run it — expect FAIL (`undefined: zoo.NewLateSniper`)**

Run: `cd bot && go test ./agent/twinbot -run LateSniper -v`

- [ ] **Step 3: Implement `LateSniper`, register it, add the `snipers` arena field and per-seat latency**

`arena.Play` sets `cfg.LatencyMs` per team: 10 for `latesniper` seats, 30 otherwise.

- [ ] **Step 4: Run the test and the zoo test — expect PASS**

Run: `go test ./agent/zoo ./agent/twinbot -race`

- [ ] **Step 5 (Opus): Measure and tune the defence**

1. `go run ./cmd/tourney --maps ../maps --fields snipers --games 16 --ticks 500 --out /tmp/sn.csv` — record wins, DNQ, mean auction spend vs the baseline mixed field.
2. Paired A/B on the `snipers` field for each of: `Auction.Aggr ∈ {2.5, 4}`, `Auction.CoverQ ∈ {0.95, 1.0}`, `Auction.PriorCover ∈ {0.15, 0.3}`, `Auction.ShotLeadMs ∈ {300, 800}` (an earlier shot gives one cooldown to answer a sniper).
3. Adopt only values that help on `snipers` **and** pass the Global Constraints rule on `mixed`/`smart` (a defence must not make us overpay against non-snipers).

- [ ] **Step 6: Test — never without a store against snipers**

```go
func TestNoStoreAgainstLateSnipers(t *testing.T)
// 1 twinbot vs 7 LateSnipers on maps famine and default, 500 ticks, 50 seeds each: DNQ count == 0.
```
Run: `go test ./agent/twinbot -run AgainstLateSnipers -v` → PASS.

- [ ] **Step 7: Commit** (`feat(zoo,auction): late-sniper opponent and tuned late-bid defence`)

### Task 3: Fast-tick safety (Review Focus 1)

**Model:** Opus.

**Files:**
- Modify: `bot/live/adapter.go:455` (fallback timer), `bot/live/adapter.go:724` (`refreshSuppliers`), `bot/live/adapter.go:813` (`runOnTick`), `onTickEvent`
- Modify: `bot/agent/twinbot/twinbot.go` (fast mode)
- Test: `bot/live/live_test.go`, `bot/agent/twinbot/bench_test.go` (create)

**Interfaces:**
- Produces: `Runner.tickGap()` (EWMA of ms between tick events, starts at `Options.TickMs`); `twinbot.Bot.SetFastMode(on bool)` (when on: `Pricing.Every = max(Every, 5)`, `Pricing.Horizon = min(Horizon, 150)`); log kind `plan` with `ms` (decision time) every tick.

- [ ] **Step 1: Benchmark the decision time**

```go
func BenchmarkOnTickCompetition500(b *testing.B) // twinbot with 2 stores on maps/competition.json at tick 250 of 500
```
Run: `cd bot && go test ./agent/twinbot -bench OnTick -benchtime 200x`
Expected: a number. Budget: p50 < 3 ms, worst < 10 ms. Record it in `results/round2.md`.

- [ ] **Step 2: Failing test — skip stale ticks**

```go
func TestBurstPlansOnlyTheNewestTick(t *testing.T)
// feed tick 12, 13, 14 events (with their zone/market/contracts) without draining; then let the loop run:
// the recording bot must see exactly one OnTick, with Tick == 14.
```

- [ ] **Step 3: Implement**

- In `onTickEvent`: if a tick is already waiting (`r.waiting`), drop the older one (newest tick wins).
- Fallback timer: `min(250 ms, 0.5 × tickGap)`, floor 15 ms.
- `refreshSuppliers` no longer blocks the loop: a goroutine refreshes `supUsed` after each tick and posts the result; `tickView` uses the last known values.
- `runOnTick` measures and logs `plan` ms; when `tickGap < 150 ms` call `SetFastMode(true)` (and false when it recovers above 300 ms).

- [ ] **Step 4: Run tests — expect PASS**

Run: `go test ./live ./agent/twinbot -race`

- [ ] **Step 5: Live check at the server's fastest setting**

Run: `caffeinate -i python3 tools/liverun.py --bots twin,economist,sniper,maniac --ticks 500 --tick-ms 500 --round-seconds 1 --out /tmp/fast`
Expected: twin finishes 1st, `grep -c '"kind":"STALL"' /tmp/fast/0-twin.jsonl` = 0, every `plan` row `ms < 50`, no duplicate contracts (use the `analyse` function of `tools/soak.py`). The server refuses tick intervals under 500 ms, so faster ticks are covered by Step 2's test only.

- [ ] **Step 6: Commit** (`feat(live): newest-tick-wins, non-blocking supplier refresh, fast mode`)

### Task 4: Live 500-tick validation with 20 teams (Review Focus 5)

**Model:** Sonnet.

**Files:**
- Modify: `tools/liverun.py` (new flags `--teams N`, `--map NAME`)
- Modify: `tools/soak.py`, `tools/crosscheck.py` (pass `--map` through)

**Interfaces:**
- Consumes: maps from `tools/mapgen.py` (`maps/<name>.zip`).
- Produces: `liverun.py --teams 20 --map competition` creates missing teams with `POST /admin/teams/named-bulk` (names `Round2 Team NN`, keys saved to `<out>/keys.json`), uploads `maps/<name>.zip` with `POST /admin/map/upload` once and uses the returned `mapId` in `game/init`. `--bots` shorter than `--teams` is padded with opponents cycling `economist,sniper,tierurgency,supplyhog,latesniper,maniac`.

- [ ] **Step 1: Implement the two flags; dry-run on the default map**

Run: `caffeinate -i python3 tools/liverun.py --bots twin --teams 8 --ticks 50 --tick-ms 500 --round-seconds 1 --out /tmp/t8`
Expected: 8 seats, twin 1st, standings printed.

- [ ] **Step 2: The real target**

Run: `caffeinate -i python3 tools/liverun.py --bots twin --teams 20 --map competition --ticks 500 --tick-ms 500 --round-seconds 1 --out /tmp/c20`
Expected: twin rank 1 or 2; in `0-twin.jsonl`: 0 `STALL`, 0 `action` rows with status 429, owns ≥ 1 store.

- [ ] **Step 3: Replay and soak at 500 ticks**

Run: `caffeinate -i python3 tools/crosscheck.py --games 1 --bots twin,economist,sniper,maniac,supplyhog,tierurgency,ratingbuilder,cheapskate --ticks 500 --tick-ms 500`
Expected: `CROSSCHECK PASS`.
Run: `caffeinate -i python3 tools/soak.py --games 5 --ticks 500`
Expected: `SOAK PASS: 5/5`.

- [ ] **Step 4: Record results in `results/round2.md`; commit** (`test(tools): 20-team and custom-map live runs; 500-tick live validation`)

### Task 5: Contested cheap drill (Review Focus 4)

**Model:** Opus.

**Files:**
- Modify: `bot/agent/supply/supply.go` (`offer` closure inside `Plan`; new param `GapOverbid float64`)
- Test: `bot/agent/policies_test.go`

**Interfaces:**
- Produces: `supply.Params.GapOverbid` (default from Step 4). Rule: for a drill `i` that is contested (free capacity < our want, or we were queued there last tick), if the next-cheapest drill with free capacity costs at least 20% more, offer `list_i + GapOverbid × (list_next − list_i)` (rounded down), never more than `list_next − 1`.

- [ ] **Step 1: Failing test**

```go
func TestSupplyOverbidsAContestedCheapDrill(t *testing.T)
// drills: price 6 (cap 100, used 90), price 30 (cap 1000, used 0); want 74 units; GapOverbid 0.5:
// the plan's submit to the price-6 drill carries offer in [7, 18] (6 + 0.5 x 24 = 18), and the total
// planned spend leaves cash >= ReserveFrac x cash.
```

- [ ] **Step 2: Run — expect FAIL; implement; run — expect PASS**

Run: `cd bot && go test ./agent -run ContestedCheapDrill -v`

- [ ] **Step 3: A/B on the spread map and the regression maps**

Run `tourney --compare` for `GapOverbid ∈ {0.3, 0.5, 0.8}` vs 0 on `--only spread,drought,competition,default --ticks 500 --games 16`.
Expected target: spread wins up from the baseline (4/12 at 1800 ticks), no cell significantly negative on the other maps.

- [ ] **Step 4: Set the default per the result; commit** (`feat(supply): outbid for a contested cheap drill when the price gap is large`)

### Task 6: Learn between rounds (Review Focus 3)

**Model:** Opus.

**Files:**
- Create: `bot/agent/twinbot/memory.go`
- Modify: `bot/agent/auction/auction.go` (seed `jumps` and `rho` from memory), `bot/cmd/bot/main.go` (flag `--memory FILE`)
- Test: `bot/agent/twinbot/memory_test.go`

**Interfaces:**
- Produces:

```go
type Memory struct {
    Version     int       // 1
    MapStores   int       // store count of the round that wrote it
    Teams       int
    Jumps       []float64 // late jumps observed (auction cover)
    Rho         float64   // clearing price / reference price
    DPC, K      float64   // calibrated demand settings
    PricesPaid  []int64   // winning prices in the round
}
func LoadMemory(path string) (Memory, bool)   // false on missing, unreadable or Version mismatch
func (b *Bot) Memory() Memory                  // snapshot at FINISHED
func (b *Bot) UseMemory(m Memory, w agent.WorldView) // ignored unless m.MapStores and m.Teams are within 25% of the current game
func (d *Decider) Seed(jumps []float64, rho float64)
```
`cmd/bot --memory round.json`: load before the lobby, save on FINISHED (write to a temp file, then rename).

- [ ] **Step 1: Failing tests**

```go
func TestMemoryRoundTrip(t *testing.T)       // Save then Load returns the same values
func TestMemoryIgnoredWhenGameDiffers(t *testing.T) // 24-store memory, 60-store game: UseMemory changes nothing
func TestCorruptMemoryIgnored(t *testing.T)  // garbage file: LoadMemory returns false, bot plays with defaults
func TestSeededCoverIsUsedFromRoundOne(t *testing.T) // Seed([500,500,500],0.4): first-round cover == Aggr x 500
```

- [ ] **Step 2: Run — expect FAIL; implement; run — expect PASS**

Run: `cd bot && go test ./agent/twinbot ./agent/auction -run Memory\|Seeded -race -v`

- [ ] **Step 3: A/B in the simulator**

Extend `bot/arena`: `Job.Memory *twinbot.Memory`. Play round 1 of a seed, take the candidate's `Memory()`, play round 2 (seed+1000, same map/field) with and without it. Run 16 pairs on the `snipers` and `mixed` fields at 500 ticks. Keep the feature on only if the paired gain is positive; otherwise the flag stays but is documented as off.

- [ ] **Step 4: Commit** (`feat(bot): carry auction and demand learning between rounds`)

### Task 7: Smarter store-shortage play

**Model:** Opus.

**Files:**
- Modify: `bot/agent/auction/auction.go` (must-win last shot)
- Test: `bot/agent/twinbot/twinbot_test.go`

**Interfaces:**
- Produces: `auction.Params.MustWinScale float64` in (0, 1]. Last-shot amount in must-win mode becomes `min(hardCap, HighBid + 1 + max(cover, MustWinScale × hardCap × danger))`, with `danger = clamp((rivalsWithoutStore + 1 − storesLeftIncludingThis) / (storesLeftIncludingThis), 0, 1)`; `danger = 1` and full `hardCap` when this is the last store. `MustWinScale = 1` reproduces today's behaviour.

- [ ] **Step 1: Keep the existing guard tests green with the default 1.0**

Run: `cd bot && go test ./agent/twinbot -run 'NoStore|Famine' -race` → PASS before and after the change.

- [ ] **Step 2: A/B**

`MustWinScale ∈ {0.5, 0.75}` vs 1.0 on `--only famine,competition,default --fields mixed,smart,self --ticks 500 --games 24`.
Adopt only if: mixed/smart `DNQ(B) 0`, self-play no-store count ≤ the A side, and net worth higher on famine.

- [ ] **Step 3: Commit** (`feat(auction): scale the must-win bid with real danger`, or a `results/round2.md` entry explaining the rejection)

### Task 8: Final gate, zip and docs

**Model:** Sonnet.

**Files:**
- Modify: `SONNET_HANDOFF.md` (section 5 results), `docs/RUNBOOK.md` (`--memory`, `plan` and fast-mode log rows), `tools/make_strategy_pdf.py` (numbers), `README_BOT.md`
- Rebuild: `bot/params.best.json`, `docs/SpiceRush_Bot_Strategy.pdf`, `dist/spicerush-bot.zip`

- [ ] **Step 1: Full regression**

Run: `cd bot && go vet ./... && go test ./... -race`
Run: `go run ./cmd/tourney --maps ../maps --fields mixed,smart,snipers,self --games 12 --ticks 50,500,1800 --seed 7000 --out ../results/final2.csv`
Expected: `DNQ 0` on mixed, smart and snipers; win counts at 500 ticks ≥ the Task 1 baseline on every field.

- [ ] **Step 2: Live gates** — Task 4 Steps 2 and 3 again on the final code. Expected: twin top 2 with 20 teams, `CROSSCHECK PASS`, `SOAK PASS: 5/5`.

- [ ] **Step 3: Rebuild the bot-only zip** with the packages `go list -deps ./cmd/bot | grep spicerush` reports (no `_test.go`), plus `go.mod`, `params.best.json`, `README.md`. Verify: unzip onto `git archive cabbd39` and run `go build ./cmd/bot`.

- [ ] **Step 4: Regenerate the PDF and update docs; commit** (`docs: round-2 results, zip, PDF`)

---

## Expected outcome

| Area | Today | Target after this plan |
|---|---|---|
| Tuned for the real format | 50/300/1800 ticks | 500 ticks |
| Opponents that bid after us | untested | tested and defended, still 0 DNQ |
| Ticks of 20–30 ms | would fall behind | newest-tick-wins, decision < 10 ms, no blocking calls |
| Live scale | 8 teams, 50 ticks | 20 teams, 60 stores, 500 ticks |
| Contested cheap drill (spread map) | 4/12 at 1800 ticks | measured gain or documented rejection |
| Rounds 2 and 3 | start from scratch | start from round 1's observations (if it measurably helps) |
