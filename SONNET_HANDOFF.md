# SpiceRush winner bot: who built what, how it works, what is open

Read this first, then the plan at `docs/superpowers/plans/2026-12-05-spicerush-winner-bot.md` (sections 1, 2 and the task blocks).
This file overrides the plan where they differ. Competition-day instructions: `docs/RUNBOOK.md`.

Branch `twin-bot`. Never push, never touch `main`, `playbot/` or `game-server/`. Commit with the trailer the session gives you.

## 1. Environment

- Go 1.27, module `spicerush` in `bot/`, standard library only. `cd bot && go test ./... -race`.
- Java is keg-only. Before any Maven or server command:
  `export JAVA_HOME=/opt/homebrew/opt/openjdk@25 PATH=/opt/homebrew/opt/openjdk@25/bin:$PATH`
- Server: `cd game-server && mvn spring-boot:run "-Dspring-boot.run.profiles=local"` (up in ~12 s, admin secret `changeme-local`, seeded team keys in README section 2).
- The server rewrites the tracked file `game-server/logs/game-server.log`. Never commit it: `git checkout game-server/logs/game-server.log && rm -f game-server/logs/*.gz`.
- Python tools need only the standard library, except `tools/charts.py` (matplotlib, installed).

## 2. Verified facts about the real server (from `tools/verify_facts.py`, all hold)

- Cancelling an ACTIVE contract right after its second-to-last delivery refunds one tick more than the deliveries still to come (q10 × 18, 5 ticks → refund 288). A contract alive on the last tick is valued by the same formula. The bot exploits both.
- A bid above your balance returns `400 {"code":"INSUFFICIENT_FUNDS"}`; `GET /leaderboard` during AUCTION shows every team's `balance`.
- Equal offers for a full drill activate in submission order; a higher offer wins the queue.
- An empty shelf priced at or above R keeps its rating; at a low price it loses 0.04 per tick.
- An over-long contract returns `400 {"error":"Contract duration must not exceed the limit of N ticks"}` and costs nothing.
- Tick 1 arrives 250–1000 ms after the last auction round closes (tick interval 1000 ms).
- The twin (section 3) reproduces the server **exactly**: `tools/crosscheck.py` replays real 6- and 8-team games and finds identical cash, ratings, stock and final scores on every tick (3 games, 49 ticks each).

## 3. What Opus built (the brain)

All of it is pure Go with no network, runs identically in the simulator and live, and is covered by tests.

### `bot/twin/` — exact copy of the server arithmetic
Ported line by line from `SimulationEngine.java`, `ContractService.java`, `ContractRefundCalculator.java`, `ScoringService.java`.
- `Params` / `DefaultParams()`: demandPerCustomer 1.5, K 3, fulfilment target 0.8 / reward 0.02 / penalty 0.05, price-delta scale 0.05, rating 0.5–5.0 (start 3.0), cancel penalty 20%, max contract fraction 0.1, 2 stores per team, cooldown 500 ms.
- Shopping: `Customers`, `Pool`, `Reservation`, `Fraction`, `Willing`, `AllocateStock` (largest remainder, ties to the lower index), `StoreSales`. Rounding is Java `Math.round` (`floor(x+0.5)`).
- Ratings: `FulfillmentDelta`, `PriceDeltas` (sales-weighted zone average, only where ≥2 stores sold), `ClampRating`.
- Contracts: `Refund` (also the score value), `CostPerDelivered(d, cancelEarly)` (`d/(d-1)`, or `0.8+0.2·d/(d-2)` when cancelled early), `MaxDuration`.
- `World`: `NewWorld`, `Submit` (same validation and up-front debit as the server), `Cancel`, `SetPrice`, `LiveContracts`, `Step` (server order: deliver, expire/activate queue by offer desc, expire active, shop, re-rate), `Score`.

### `bot/agent/api.go`, `bot/agent/model.go` — the agent interface
- `Agent{Name, OnLobby, OnAuction, OnTick}`. Views carry only what the real API exposes (own stock/price/contracts, every store's rating and owner, every team's cash). IDs are dense indices 0..n-1.
- `model.go`: `Pools(view, store)`, `StaticPrice(R, c) = round((R+c)/2)`, `ParkPrice(R) = ceil(R)+1` (zero willing demand, so an empty shelf costs no rating), `BestStaticPrice`.

### `bot/sim/` — full-game simulator
`Run(cfg, agents)` plays the sequential auction with the server's rules (range, deadline, store cap, must exceed the high bid, leader cannot raise, affordability, 500 ms cooldown including rejected bids, award to the first eligible bidder from the top), then PLAYING on the twin. Per-agent latency and jitter, 50–100 ms slices, deterministic by seed. `Result` has net worth, stores, auction spend, DNQ, `Stats` (stockout ticks, lost units, rejected actions). A 20-team 1800-tick game takes ~10 ms with trivial agents. `testdata/default.json` is the bundled map.

### `bot/agent/estimator/`
- `Rivals`: infers rival selling prices from public rating changes (own price term reveals the zone's sales-weighted average price; each rival's rating change then reveals its price).
- `Calibrator`: grid search over demandPerCustomer (1.0–3.0, step 0.01) and K (1.5–6, step 0.25) using observations where sales were not stock-limited; "confident" after ≥3 observations with a unique zero-mismatch cell. `ParseDurationLimit` parses the server's duration error.

### `bot/agent/pricing/` — price policy
Parks at `ceil(R)+1` when the shelf will be empty. Otherwise takes the static optimum and, when rivals share a zone, searches integer prices with a rollout of the local zone (own and rival ratings evolve under the twin's rules) over a horizon, weighing profit now against rating gained; then raises the price until willing demand fits the stock. Defaults: Horizon 400, Every 3 ticks, RivalWeight 1, MinMargin 0.05, Step 3. On the last tick unit cost is the salvage value (cheapest list price).

### `bot/agent/supply/` — contract policy
Rolling contracts: cancel one tick before expiry when not needed, renew so the replacement delivers right after, size to expected sales plus a shelf buffer capped by free shelf, cheapest drill with free capacity, overbid up to the clearing drill's price only when a drill is contested, cancel stuck QUEUED contracts, last contract overruns the final tick by one, nothing signed when the cap makes delivery impossible. Defaults (from the experiments): BufferTicks 1, DurCap 40, MinDur 3, ReserveFrac 0.1, Overbid 0, CancelEarly true.

### `bot/agent/auction/` — auction policy
Value of a store = forecast profit over the game (twin model, expected ownership of not-yet-sold neighbours). Reference prices = surplus over the first store that will go unowned, scaled so total spend fits total cash; `rho` tracks (winning price / reference price) and sets the expected price of later stores. Ceiling = profit minus the Monte-Carlo expected surplus of the best later store, capped by cash minus a working-capital reserve. **Bid amount:** one shot at the last safe moment (`SafeMs` + 100 ms) of `visible high bid + 1 + cover`, never above the ceiling or `1 + richest rival with an open slot`. Cover = `Aggr` × the `CoverQ` quantile of the late jumps observed so far (how much the high bid rose after our shot time in earlier rounds), or `PriorCover` × ceiling before 3 rounds of data. **No-store guard:** if we own nothing and the remaining stores minus rivals' open slots drops below `DNQMargin`, it bids from 3 s before the deadline, starting just above the high bid and doubling the cover after each cooldown, and bids the hard cap (cash minus one store's reserve) only if it is still not leading at the last safe shot. Defaults: Aggr 1.25, PriorCover 0.05, CoverQ 0.8, DNQMargin 2, MCSamples 48, CostDur 12, ReserveTicks 8, MaxFrac 0.9. `Decider.Log` writes one `auction` row per round.

### `bot/agent/twinbot/` — the composed Agent
`OnAuction`: park price on every newly won store, then the auction decision. `OnTick`: observe the last tick (calibration and rival inference) → expected sales at the target price → supply plan → final prices given the stock that will be on the shelf. `Params{Auction, Pricing, Supply, Calibrate, Safe}` is JSON-serialisable; `Safe` turns off the rival model. `Bot.Log` receives a `price` row per store and tick.

### `bot/agent/zoo/simple.go`
`Naive` (copy of the reference bot) and `Economist` (team baseline). Do not change them.

### Tests (all green with `-race`)
`twin` (manual's worked example 3.013889 / 2.981778, refund timeline, queue priority, shelf overflow), `sim` (auction rules, determinism, no hidden-state leaks), `agent` (pricing, supply, auction valuation, calibration), `agent/twinbot` (vs naive, Economists, self-play, wrong announced demand, 200-seed no-store stress: 0 failures).

## 4. What Sonnet built (the body: it connects the brain to the server, and the tooling around it)

### `bot/live/` — live client and adapter (plan Task 3)
- `client.go`: REST client, JSON integers only, 1.5 s timeout, retries once after a 429 using `Retry-After`; bids are never retried. `IsNoResponse(err)` tells a timeout from a rejection.
- `sse.go`: `Stream(ctx)` returns an ordered channel backed by an **unbounded** queue, so no auction event is ever dropped; reconnect with backoff 100 ms → 2 s, a `Reconnected` marker after each re-open, 45 s watchdog. (The plan asked for separate channels per event kind; one ordered unbounded queue gives the same guarantee and keeps event order.)
- `clock.go`: estimates the server clock from the first sight of each auction round (a lower bound over rounds), RTT p99, `SafeMs` = p99 + 150 ms (+250 ms until 3 rounds have been seen).
- `executor.go`: sends cancels first (their refund funds the new orders), then the rest in parallel. Every submit stays **pending** until a `contracts` event shows it, and the adapter feeds pending submits to the bot as synthetic QUEUED contracts (`ID -1`), so a timed-out request that actually succeeded is never ordered twice.
- `adapter.go` (`Runner`): the state machine. Maps server ids to dense indices (sorted ascending; teams sorted by name, Spectator excluded), builds `AuctionView`/`TickView` as fresh snapshots (the bot keeps the previous view), runs the 50 ms auction slices, polls the leaderboard every 500 ms in the auction (rival cash), sends bids through one sender that respects the cooldown, derives each closed round's winner from store ownership (not `currentLeader`, which is wrong on `FALLBACK`) and the price from the winner's balance drop, **arms a watcher on the last round that polls `/game/state` every 20 ms and sends tick-0 contracts the moment PLAYING starts**, probes the server's contract limit at that moment and reconciles it with `--ticks` (`TICKS_MISMATCH`), then runs one `OnTick` per tick when `zone-stats`, `market` and `contracts` of that tick have arrived (250 ms fallback).
- `chaos.go`: fault injection for soak tests (timeouts before and after the server answered, forced stream drops).

### `bot/cmd/bot` — entry point
`--api-key`, `--ticks` required; `--server`, `--agent twin|<opponent>`, `--dpc`, `--k`, `--tick-ms`, `--params file.json`, `--safe`, `--log file.jsonl`, `--chaos-timeout`, `--chaos-kill`. A file lock refuses a second bot on the same key. The JSONL log has `lobby` (full map), `closed`, `bid_sent`, `action` (every request with its status), `price`, `tick`, `state` (end-of-tick state for the replay), `finished`.

### Opponents and maps (plan Task 9)
- `bot/agent/zoo/variants.go`: `baseline`, `sniper`, `ratingbuilder`, `supplyhog`, `maniac`, `dumper`, `cheapskate`, `tierurgency` (from the strategy PDF, section 6); `ByName(name, seed)` jitters numeric parameters ±15%. Their restocking is **cash-aware** (shortens contracts to what cash allows).
- `tools/mapgen.py`: maps that follow `generation.json` (3 stores and 335 population per player, ~4 stores per zone, 21% two-zone stores, 7 drills at 22 ±20%, capacity 1.13 × population × 1.66). The Default-size output matches the bundled map within 1% on population and capacity. Presets: default, competition (60 stores), drought, famine, glut, bigzone, tinyshelves, spread, duel. Writes the server ZIP and the simulator JSON; all ZIPs upload with HTTP 200.

### Verification and evidence tools
- `tools/verify_facts.py` (Task 1), `tools/liverun.py` (run a full real game with a mix of bots), `tools/crosscheck.py` + `bot/cmd/replay` (Task 10: replay real logs through the twin, compare every tick), `tools/soak.py` (Task 13: repeated real games with injected faults).

### Tournaments and tuning (plan Task 12)
- `bot/arena/`: plays one game with a field (`mixed` = candidate + all opponents cycling, `smart` = candidate + tierurgency/sniper/supplyhog/ratingbuilder, `self` = candidate + copies + one variant), shuffles seats by seed, returns rows; bootstrap helper.
- `bot/cmd/tourney`: CSV per agent per game, summary per (map, field, ticks, dpc), `--compare alt.json` for paired A/B with a bootstrap interval, `--trace` for one game's per-tick trace.
- `bot/cmd/tune`: random search + successive halving over `twinbot.Params`, default parameters always configuration 0, any game without a store disqualifies. Score = geometric mean of (net worth / best rival's net worth); raw net worth would be dominated by 1800-tick games (documented deviation from the plan). Writes `bot/params.best.json`.
- `tools/charts.py`: net worth vs best rival, spend and rank by agent, price/rating trajectories. The plan's "auction price ÷ forecast profit by round" chart needs the bot's valuation log, which is not recorded; not produced.
- `tools/experiments.py`: runs the plan's Task 13 A/B experiments and writes `results/experiments.md` for Opus to read.

## 5. Results (final code)

**Real server** (local, default map, 24 stores):

| Game | Result |
|---|---|
| 8 teams: twin vs economist, sniper, maniac, supplyhog, tierurgency, ratingbuilder, cheapskate; 50 ticks × 500 ms | **1st, 342,062**; 2nd supplyhog 195,464; no rejected requests |
| 6 teams, server demandPerCustomer **1.66**, bot told 1.5 | **1st, 438,849** vs 272,185; calibrated to 1.66 by tick 3, confident in 94 of 100 rows (2 of 100 before the fix) |
| 4 teams, 30 ticks, no faults | **1st, 303,290** |
| Soak with injected timeouts and stream drops (final code, 5 games) | **5/5 clean, 1st in all 5**; earlier code: 20/20 clean (Sonnet), then 10/10 |
| Cross-check (twin vs real server), 5 games of 6–8 teams | cash, ratings, stock and final scores identical on every tick |

**Simulator**, fresh seeds, 8 maps × 50/300/1800 ticks, 12 games per cell: mixed field **256/288 wins**, smart field
**251/288 wins**, **0 games without a store**. Self-play: no store only on the famine map (6 stores for 8 teams), at the
structural minimum. Weak cells: famine (the bot pays the hard cap to secure a store: deliberate insurance) and the
`spread` map at 1800 ticks (4/12; one drill at 6 and the rest at 30–40, the cheap drill is contested and `Overbid` is 0).
Games under 30 ticks (2-tick contract cap) are only marginally profitable for anyone; the bot still wins most of them.

**Experiments** (`results/experiments.md`, paired A/B, 18 cells each): cancel-one-tick-early +5.3% (+10% at 50 ticks);
rating-aware pricing +5.9% (+12% at 1800); contracts up to 40 ticks +3.8% vs 12; no drill overbid +2.4%. The late-jump
cover parameters have no effect in the simulator (no simulated opponent bids after our shot). **Tuning** with the
corrected objective found nothing better than these defaults; `bot/params.best.json` = defaults.

## 5b. Round 2 (improvement plan `docs/superpowers/plans/2026-12-05-spicerush-bot-improvements.md`)

Full log: `results/round2.md`. In short, for the announced format (always 500 ticks):
- Tuning at 500 ticks: defaults already optimal (tuner and A/B agree).
- Fast ticks: decision p99 0.9 ms; newest-tick-wins batching, half-tick fallback, no blocking request in the loop.
- Late snipers (new opponent and field): must-win now makes one last-moment shot once late bidding is seen (was 50/50
  games without a store against snipers on the famine map, now 0/50); `Aggr` 4.
- Contested cheap drill: `GapOverbid` 0.2 (+17%/+14% on the spread map).
- Learning between rounds: `--memory FILE` (better or equal in 12/12 cells, never worse).
- Store shortage: `MustWinEase` 0.8 (famine +47%/+36%, no store lost).
- Final regression at 500 ticks, fresh seeds: mixed 102/108, smart 105/108, snipers 101/108 wins, 0 games without a store.
- Live: 20 teams on the 60-store map, 500 ticks: 2nd of 20 (2.8% behind 1st), 0 stalls, 0 rejections; cross-check at
  500 ticks identical on all 499 ticks.

## 5c. Round 3 / v3 (plan `docs/superpowers/plans/2026-12-05-spicerush-bot-round3.md`, log `results/round3.md`)

- New tools: `bot/eval` (loss = growth + hinge vs best rival + CVaR, bootstrap p-values, Benjamini–Hochberg, power,
  adoption gate; `tourney --compare` prints `VERDICT`), `cmd/tune --opt cmaes` (separable CMA-ES, common random numbers,
  racing), `bot/league` + `cmd/league` (empirical game, Nash by fictitious play, PSRO; field `nash`), `--chaos-latency`.
- Adopted: rival-budget depletion (+5.1%, 7/9 cells). Rejected by the gate: CrowdQ, OverlapPenalty, PacingRate, CMA-ES
  and PSRO parameter sets (better growth, worse tail or a lost store).
- v3 live, 20 teams, 60 stores, 500 ticks: 1st with 6.89M vs 3.32M. Zip: `dist/spicerush-bot-v3.zip`.

## 6. Rules for the next person

- Do not edit `bot/twin/`, `bot/agent/{auction,pricing,supply,estimator,twinbot}/` or `bot/agent/api.go` unless you are Opus; write the problem under section 7 with a failing test or a log excerpt.
- Every money-spending path (bid, contract, cancel) needs a test that runs without the network.
- `go test ./... -race` must be green before every commit.

## 6b. Opus review of Sonnet's work

Sonnet's work is sound: the live client, the adapter's id mapping and view snapshots, the idempotent executor,
the clock, the replay cross-check and the soak harness all hold up under review and real games. Found and fixed:

1. **Restart mid-game ordered all supply twice** (`live/adapter.go`). The runbook says to restart the bot if it
   dies; the restarted bot treated the reconnect snapshot as the start of PLAYING, reset the tick to 0 and planned
   tick-0 contracts before the snapshot of the existing contracts arrived. Now a process that joins during PLAYING
   acts on the next complete tick. Regression test `TestRestartMidGameDoesNotReplanFromScratch`.
2. **The first auction round was valued with 0 cash** (`live/adapter.go`). Balances are 0 in LOBBY and the server
   assigns the starting balance when the auction starts; the bot skipped round 1. Found through the new auction log.
   Test `TestAuctionStartAssumesStartingBalance`.
3. **`tools/experiments.py` produced empty results**: relative paths resolved from `bot/`, errors were discarded.
4. **`cmd/tune` objective** (net worth / best rival) rewarded starving rivals on the drought map; its pick was
   13.6% worse on held-out maps. Now: paired log gain over the defaults on the identical game.
5. Restart during the AUCTION: stores already owned are marked as auctioned (unsold earlier rounds stay unknown).
6. **Tick bursts ordered supply twice** (`live/executor.go`): pending submits were registered inside the sending
   goroutine, so when a paused server replays missed ticks back to back the next plan could re-order the same supply.
   Now registered synchronously before sending. Test `TestBurstOfTicksDoesNotOrderTwice`.
7. A main-loop watchdog dumps every goroutine's stack and logs `STALL` if the loop stops for 10 s.

Two soak failures after these changes were **not** bot bugs: `pmset -g log` shows the Mac idle-sleeping during both
games (245 s and 480 s). Every process froze, and on wake the server replayed the missed ticks in a burst (which is
how item 6 was found). `tools/soak.py` and `tools/crosscheck.py` now run under `caffeinate -i`, and `liverun.py`
waits long enough that a paused server is not counted as a bot failure.

Also found through the soak's 30-tick games and fixed in Opus's supply policy (not in Sonnet's code):
- a store whose expected sales exceed its shelf never had its expiring contract cancelled, while the replacement was
  sized assuming the cancel: two deliveries into one full shelf, the excess destroyed. Small-shelf map, 30 ticks:
  net worth 70k → 179k, destroyed units 3,472 → 239, wins 1 → 12 of 12;
- with a 2-tick contract cap the early cancel fired before the only delivery (80% refund, nothing delivered):
  default map at 20 ticks 42k → 86k.

## 7. Questions for Opus, with answers

1. *Economist cannot trade in long games* — fixed: `zoo.Economist.OnTick` now uses the cash-aware restock.
2. *Cash after the auction too low* — the cause was the bid amount, not the reserve. The auction bid a
   valuation-based "market price" (65–80k) while rivals paid 3–6, and must-win always bid the hard cap. Now it bids
   the visible high bid plus a cover learned from late jumps, capped by the ceiling; must-win starts cheap and bids
   the hard cap only if still contested at the last safe shot. Famine map wins went from 0–2 of 16 to 2–15 of 16
   depending on the field; competition map 50 ticks from 8 to 14 of 16 (simulator, paired seeds).
3. *Calibration rarely confident* — fixed: the stock at the shopping step is computed from the contracts active at
   the start of the tick (it used the supply plan's forecast), and sold-out ticks bound demand from below. Real
   server: confident in 92–94 of 100 rows, correct value 1.66 by tick 3.
4. *Auction log* — added: one `auction` row per round (profit, later surplus, reference price, rho, ceiling, cover,
   must-win, hard cap, budget).
5. *baseline/naive bid once* — left as is: faithful to the reference bot.

## 7b. Earlier question list (kept for history)

1. **Economist cannot trade in long games.** It signs `MaxDuration` contracts (180 ticks at T=1800) whose up-front cost exceeds its cash, so every order is rejected and it ends at ~100,000. Evidence: `bot/arena` mixed field T=1800, Economist net worth 99,994. This made the plan's "7 Economists" field meaningless for long games, so the `smart` field now uses tierurgency/sniper/supplyhog/ratingbuilder (cash-aware). Decide whether to make `zoo.Economist` cash-aware too (I did not touch it).
2. **Cash after the auction can be too low to run the supply plan.** In a real 8-team game the bot paid 79,552 for one store and had 19,085 cash at tick 0 for two stores; the supply policy then signed 3-tick contracts of 13–160 units every tick (3-tick contracts deliver once with cancel-early). Is `Auction.ReserveTicks` (8) too small, or should the supply plan prefer a longer contract with a smaller quantity over `dur--`? Log: any `*-twin.jsonl` from `tools/crosscheck.py`, rows `state` tick 0 and `action` with `act` 1.
3. **Calibration rarely becomes confident on the real server** (2 of 100 price rows). It requires ticks where the store sold less than it had on the shelf; with the one-tick buffer most ticks are stock-limited. It does no harm when the announced values are right. Do you want a probe price (the plan's Task 5 mentions it) or a different observation rule? Real-server test with a wrong announcement: see section 5.
4. `twinbot` logs `price` rows but the auction's reference prices and `rho` are not logged, so the plan's "price paid ÷ forecast profit" chart cannot be drawn. Add a `Log` hook in `auction.Decider` if you want it.
5. Opponent `baseline` and `naive` never recover from a failed first bid (they bid once). That is faithful to the reference bot, but it makes them weak fillers in tournaments.

## 8. Status of the plan

Done: Tasks 0–13 (Task 13: experiments read, parameters frozen, soak passed, runbook written).
Open, only if needed:
- **ZONE_PARALLEL auctions are not supported** (plan Task 14). Build it only if the organisers announce that mode.
- The late-jump cover (`Auction.Aggr`, `CoverQ`, `PriorCover`) cannot be tuned in the simulator because no simulated
  opponent bids after our last-moment shot. Watch the `auction` rows (`jumps`, `cover`) in round 1 of the event; if
  stores are lost to late snipers, raise `Aggr` in the params file between rounds.
- Self-play at 1800 ticks: copies of the bot share the market roughly evenly; no margin collapse was observed.
