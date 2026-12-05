# SpiceRush Winner Bot ("Twin") Implementation Plan

> **For agentic workers:** each task below is a self-contained brief for ONE agent session (Opus or Sonnet as marked). Do not spawn subagents. Give the agent sections 1–4 plus its own task block. Steps use checkbox (`- [ ]`) syntax. Work TDD: write the listed test, watch it fail, implement, watch it pass, commit.

**Goal:** A Go bot that maximizes summed net worth over the three competition rounds, with zero DNQ risk, by playing every decision against an exact copy of the server's own arithmetic.

**Architecture:** One pure-Go "digital twin" package reproduces the server's shopping, rating, contract and refund maths bit-for-bit. The same twin powers (a) the live bot's decisions (price search, supply planning, store valuation), (b) an offline full-game simulator, and (c) a tournament/tuning harness that picks parameters against a zoo of opponents. Policies talk to an `Agent` interface that is identical in simulation and live play, so what we tune is what we ship.

**Tech Stack:** Go 1.22+ (bot, twin, simulator, tournaments; stdlib only), Python 3 (map generator, live-server runner, charts), JDK 25 + Maven 3.9 (local game server). Neither Go nor a Java runtime is installed on the dev Mac yet — Task 0 installs them.

**Spec:** `README.md`, `docs/GAME_MANUAL.md`, `hackitall1.md`, `SpiceRush_Strategy_Validation.pdf`, and the server source under `game-server/src/main/java/com/hackathon/retail/service/` (`SimulationEngine.java`, `AuctionService.java`, `ContractService.java`, `ContractRefundCalculator.java`, `ScoringService.java`). Section 2 below records what the source says where it goes beyond the manual.

---

## 1. Global Constraints

- All write-request numbers are JSON integers. Round before sending; never send `44.0`.
- Never hardcode the map, team count, tick count, `demandPerCustomer`, or `k`. Read or infer them at runtime (Task 5).
- A round with no store won (DNQ) is unacceptable. Every auction policy must pass the DNQ tests in Task 8 with 0 failures.
- All money-spending code paths (bid, contract, cancel) are pure functions of an observation struct and are unit-tested without the network.
- Server rounding is Java `Math.round(x)` = `floor(x + 0.5)`. Use `math.Floor(x + 0.5)` everywhere in the twin, never `math.Round` on values that could be negative.
- Rate limits: 100 writes/s (burst 200), 1000 requests/s, bid cooldown 500 ms per team including rejected attempts, 12 SSE opens/min. Honour `Retry-After`.
- One SSE stream per API key. Never run two bots on one key.
- `playbot/` stays untouched; it is an opponent. New code goes in `bot/` (Go module `spicerush`) and `tools/` (Python).
- The live bot must keep playing if any estimator or optimiser fails: every policy has a closed-form fallback (given in its task) and `--safe` forces the fallbacks.
- Commit after every passing task step group; `main` must always build and play a full game.

## 2. What the server source says (read this before any task)

These were verified by reading the Java source on 2026-12-05. Task 1 re-verifies each against a running server; if any fails, stop and report, because later tasks depend on it.

| # | Fact | Source | Consequence |
|---|---|---|---|
| F1 | An ACTIVE contract's refund counts `durationTicks − (currentTick − startTick)` ticks, which is always **one more** than the deliveries still to come. | `ContractRefundCalculator.calculate` | Cancelling right after the second-to-last delivery returns 1.6 ticks of cost for giving up 1 delivery. Cost per delivered unit drops from `d/(d−1)` to `0.8 + 0.2·d/(d−2)`: 1.133 instead of 1.25 at d=5, 1.022 instead of 1.053 at d=20. **Always cancel one tick before `endTick`.** |
| F2 | Final score values live contracts with the same refund formula. | `ScoringService` | A contract that overruns the last tick by ≥1 tick costs the same as F1. Never let a contract expire exactly on the final tick; never dump or under-order at the end. |
| F3 | Shelf stock is valued at the map's cheapest list price. | `ScoringService.buildSupplierCostMap` | Stock bought at the cheapest list price holds its value. A buffer on the shelf is free; stockouts are never necessary. |
| F4 | Demand for a store depends only on its own price and its customer share. Customer share depends only on ratings. Rival prices act only through the slow rating term. | `SimulationEngine.simulateShopping` | Each store is a local monopolist per tick. Price is an investment decision in rating, not a price war for today's customers. |
| F5 | Ratings never decay. Per tick: fulfilment term in [−0.04, +0.004]; price term `0.05 × (zoneAvg − p)/zoneAvg`, sales-weighted, only where ≥2 stores sold. | `updateRatings` | A rating point gained is worth its extra customers for every remaining tick. Its value scales with the remaining horizon. |
| F6 | Every store's rating and owner is public each tick (`zone-stats`); every team's balance and total revenue is public each tick (`tick` leaderboard) and on `GET /leaderboard` during the auction. | `broadcastEvents`, `GameController` | We can compute our own customers exactly, infer the zone's average selling price from our own rating change, and track every rival's cash and open store slots during the auction. |
| F7 | A bid above a team's balance is rejected (`INSUFFICIENT_FUNDS`). | `AuctionService.placeBid` | `max(cash of rivals with an open slot) + 1` is a guaranteed winning bid. |
| F8 | The leader cannot raise its own bid, and deadlines never extend. | `placeBid` | Leading early is a liability. Bid once, as late as is safe. |
| F9 | Sequential auction order is the iteration order of a `HashSet<Store>` with identity hashes: unpredictable. Every store is auctioned exactly once, so the set of stores still to come is always known. ZONE_PARALLEL batches follow zone id order. | `GameService` (`resolveMapStores`, `calculateBatches`) | Order cannot be predicted; the remaining set can be simulated. |
| F10 | The tick scheduler runs from auction start with period `tickIntervalMs`; PLAYING begins when the last round closes. Tick 1 arrives 0..tickInterval after that. Contracts need PLAYING. | `SimulationEngine.startSchedulers`, `auctionTick` | Contracts must be submitted within milliseconds of the phase change or the first delivery slips a tick. |
| F11 | Queued contracts activate by `offeredPrice` descending; equal offers in stored order (expected: submission order). ACTIVE contracts are never displaced. Cancelling a QUEUED contract costs 20% of its whole cost. | `processSupplierQueue`, refund | Being queued is expensive either way. Only request quantity that is free now, and outbid when a cheap drill is contested. |
| F12 | Willing demand is 0 at `price ≥ R`, and zero demand gives zero fulfilment change. | `computeFulfillmentDelta` | Park the price at `ceil(R)+1` whenever the shelf will be empty at the next shopping step. |
| F13 | The organisers' map generator settings in `game-server/src/main/resources/config/generation.json`: 3 stores per player, 335 population per player, about 4 stores per zone, 7 suppliers, 79% single-zone / 21% two-zone stores, base price 22 ±20%, supplier capacity multiplier 1.13, `demandPerCustomer` 1.66. | file | A 20-team map is about 60 stores for 40 slots: a third of stores stay unowned. `demandPerCustomer` on the day may be 1.66, not 1.5. |

Default-map reference numbers used in tests: average list price 153/7 = 21.857142…, `R = 3 × avg = 65.571428…`, cheapest list price 18, cost per delivered unit with F1 at d=5 on the 18 drill = 20.4, static profit price = 43.

## 3. The strategy in one page

**Auction (largest lever).** A store's value is its forecast profit `Π`, computed by the twin from zone populations, shelf size, expected ownership of neighbours and the game length. Three rules sit on top:
1. *Budget-clearing reference price.* With equal budgets and more stores than slots, competitive prices are `ref_s = μ × max(0, Π_s − Π_marginal)`, where `Π_marginal` is the profit of the first store that will be left unowned and `μ ≤ 1` scales total spend to total cash. In long games `Π` is in the millions and cash is 100,000, so `μ ≪ 1` and the auction is about spending the whole budget on the best customers. In short games `μ = 1` and the auction is about not overpaying.
2. *Opportunity cost.* Our ceiling is `Π_s` minus the expected surplus of the best store we could still buy later, estimated by Monte-Carlo over random orders of the known remaining set.
3. *Execution.* One bid per round at the last safe moment, amount `min(ceiling, guaranteed-win bid, what the field has been paying)`. A hard DNQ guard switches to must-win when `remaining rounds ≤ rivals' open slots + margin`.

**Supply.** Longest affordable contracts, always cancelled one tick before expiry (F1), renewed with one tick of overlap when the drill has spare capacity and bridged from a one-tick shelf buffer when it does not. Drill choice by merit order: estimate the market-clearing drill and offer up to its list price on cheaper drills when they are contested. Contracts fire inside the tick-0 window (F10).

**Pricing.** Each tick, for each store, search integer prices with the twin and pick the one that maximises `immediate profit + λ × rating change`, where `λ` is the money value of one rating point over the remaining horizon. Closed form for intuition: `p = (R + c)/2 − λ·0.05·R / (2·zoneAvg·customers·dpc)`. This starts a few units under the monopoly price and rises to it in short games, and plays a full rating race in long ones. Rival prices come from our own rating residual (F6). Price parks at `ceil(R)+1` when the shelf will be empty.

**Selection.** Every numeric choice above is a parameter tuned by tournament against a zoo of opponents (including copies of itself, the team's Economist and TierUrgency policies, and the reference bot) on generator-faithful maps, with paired seeds.

## 4. File structure and shared interfaces

```
bot/
  go.mod                       module spicerush, go 1.22
  twin/                        pure server arithmetic, no I/O
    params.go                  Params
    shop.go                    Customers, Pool, Willing, AllocateStock
    rating.go                  FulfillmentDelta, PriceDeltas
    contract.go                Refund, CostPerDelivered, MaxDuration
    world.go                   World, Step (one full tick), Score
  agent/
    api.go                     Agent, WorldView, AuctionView, TickView, Action types
    estimator/                 Calibrate (dpc,k,T), RivalPrices
    pricing/                   MPC price policy
    supply/                    ladder supply policy
    auction/                   valuation, clearing price, ceiling, executor decision
    zoo/                       opponent agents
    twinbot.go                 composes the three policies into one Agent
  sim/                         full-game simulator (auction + playing) driving Agents
  live/                        HTTP + SSE client, clock sync, phase watcher, action executor
  cmd/bot/                     live entry point
  cmd/tourney/                 offline tournaments, CSV out
  cmd/tune/                    parameter search
tools/
  mapgen.py                    generator-faithful map ZIPs + JSON for the Go sim
  liverun.py                   drives a real server through the admin API
  crosscheck.py                compares sim trace with real server trace
  charts.py                    pitch charts from tournament CSV
  fixtures/                    captured real API JSON
```

Shared types (defined in Task 2 and Task 4; every later task uses these names exactly):

```go
// twin/params.go
type Params struct {
    DPC, K                              float64 // demandPerCustomer, demandElasticityK
    FulfillTarget, RewardScale, PenaltyScale, RatingDeltaScale float64
    MinRating, MaxRating, InitialRating float64
    CancelPenaltyPct                    int
    MaxContractFrac                     float64
    PlayingTicks                        int
    MaxStoresPerTeam                    int
    BidCooldownMs, RoundSeconds, TickMs int
    StartingBalance                     int64
}
func DefaultParams() Params // manual defaults: 1.5, 3, 0.8, 0.02, 0.05, 0.05, 0.5, 5.0, 3.0, 20, 0.1, ...

// twin/world.go
type Store    struct{ ID int; Name string; Shelf int; Owner int; Rating float64; Stock int; Price int64; Zones []int } // Owner -1 = unowned
type Zone     struct{ ID int; Pop int; Stores []int }
type Supplier struct{ ID int; Price int64; Cap, Used int }
type Contract struct{ ID, Team, Supplier, Store, Qty int; Offer int64; Dur, Submitted, End int; Start int; Status int } // Start -1 = not started
type World    struct{ P Params; Tick int; Stores []Store; Zones []Zone; Suppliers []Supplier; Contracts []Contract; Cash []int64; Revenue []int64 }

// agent/api.go
type Agent interface {
    Name() string
    OnLobby(v WorldView)
    OnAuction(v AuctionView) []Bid       // called on every auction event and every 50 ms timer slice
    OnTick(v TickView) []Action          // called once after each tick event, and once at PLAYING start with Tick=0
}
type Bid    struct{ RoundID int; Amount int64 }
type Action struct{ Kind int; Store, Supplier, Qty, Dur, ContractID int; Price int64 } // Kind: SetPrice, Submit, Cancel
```

`WorldView`, `AuctionView`, `TickView` carry only information the real API exposes (own stock/price/contracts, all ratings/owners, leaderboard cash/revenue, suppliers' `Used`). The simulator must not leak hidden state through them.

## 5. Review Focus

Failure modes no single task's happy path covers; each has its test in the named task.

1. **Parameters differ from defaults on the day** (dpc 1.66, k ≠ 3, 1800 ticks). Expected: bot calibrates within 3 selling ticks and never prices at ≥ R by mistake. Test in Task 5.
2. **SSE drops during the auction or the tick-0 window.** Expected: reconnect, resync from snapshot, no duplicate contracts, no missed final bid. Test in Task 3.
3. **A contract request times out but succeeded.** Expected: no double order; reconcile against the next `contracts` event. Test in Task 3.
4. **A contested cheap drill leaves our contract QUEUED.** Expected: shelf buffer covers the gap, price parks if stock would hit zero, no 20% cancel unless the wait exceeds `0.2 × d` ticks. Test in Task 7.
5. **Everyone waits in the auction, so early stores go unsold and the tail gets crowded.** Expected: DNQ guard fires early enough that we still own a store. Test in Task 8.

---

## 6. Tasks

Dependency waves (tasks inside a wave can run in parallel sessions):

| Wave | Tasks |
|---|---|
| 1 | T0 → then T1, T2 in parallel |
| 2 | T3, T4, T9 (needs T2 types only) |
| 3 | T5, T6, T7, T8, T10 |
| 4 | T11, T12 |
| 5 | T13; T14 only if organisers announce ZONE_PARALLEL |

### Task 0: Toolchain and module skeleton — *Sonnet*

**Files:** Create `bot/go.mod`, `bot/twin/doc.go`, `tools/README.md`.

- [ ] Install Go ≥1.22 and a JDK 25 (`brew install go` and SapMachine or Temurin 25). Verify `go version`, `java -version`, `mvn -v`.
- [ ] `cd game-server && mvn spring-boot:run "-Dspring-boot.run.profiles=local"`; confirm `curl localhost:8080/health` returns UP.
- [ ] Create the Go module `spicerush` under `bot/` with the directory tree in section 4 (empty packages with a `doc.go`). `cd bot && go build ./...` passes.
- [ ] Commit.

### Task 1: Verify the facts on a live server and capture fixtures — *Sonnet*

**Files:** Create `tools/verify_facts.py`, `tools/fixtures/*.json`.

**Produces:** a script that exits 0 only if F1, F2, F7, F10, F11, F12 hold; JSON fixtures of every SSE event type and of `GET /game/state`, `/suppliers`, `/stores/{id}`, `/leaderboard`.

- [ ] Write `verify_facts.py` using only `urllib` and the admin API (`named-bulk` teams → `game/init` with `tickIntervalMs 2000, playingTicks 30, auctionRoundDurationSeconds 2` → `publish` → `start-auction`). It plays two scripted teams and asserts:
  - F1: contract `q=10, offer=18, dur=5` submitted at tick `s`; cancel immediately after the tick event `s+4`; balance rises by exactly `floor(0.8 × 2 × 180) = 288`; store received exactly 30 units.
  - F2: a contract ACTIVE on the final tick with 2 refund ticks left adds exactly `288` to the final score.
  - F7: a bid of `balance + 1` returns 400 `INSUFFICIENT_FUNDS`.
  - F10: record wall-clock gap between the last `auction` CLOSED event and the `tick` 1 event over 5 games; print min/median/max.
  - F11: two teams submit to the same drill for its full capacity at offers 18 and 19; the 19 offer activates, the 18 stays QUEUED. Then two equal offers: record which activates (earlier or later submission) and print it.
  - F12: store with price `ceil(R)+1` and no stock keeps rating exactly 3.0 after a tick.
- [ ] Save one raw sample of each SSE event and each GET response to `tools/fixtures/`.
- [ ] Run; expected output ends with `ALL FACTS HOLD`. If one fails, write the observed behaviour at the top of this plan's section 2 and stop.
- [ ] Commit.

### Task 2: The twin — exact server arithmetic — *Opus*

**Files:** Create `bot/twin/{params,shop,rating,contract,world}.go` and `bot/twin/*_test.go`. Port from `SimulationEngine.java` line by line; keep the Java evaluation order.

**Produces:**

```go
func Customers(pop int, rating, sumOwnedRatings float64, nOwned int) int   // round(pop*r/sum); pop/nOwned if sum==0
func Pool(customers int, dpc float64) int                                    // round(customers*dpc)
func Reservation(p Params, avgListPrice float64) float64                     // K * avg
func Willing(pool int, price int64, R float64) int                           // round(pool*max(0,1-price/R))
func AllocateStock(stock int, demand []int) []int                            // largest-remainder, ties to lower index
func FulfillmentDelta(p Params, demanded, sold int) float64
func PriceDeltas(p Params, sales []Sale) map[int]float64                     // per store id; Sale{Zone,Store,Qty int; Price int64}
func Refund(c Contract, currentTick int, penaltyPct int) int64
func CostPerDelivered(d int, cancelEarly bool) float64                       // d/(d-1) or 0.8+0.2*d/(d-2)
func MaxDuration(p Params) int                                               // max(1, min(T, floor(T*frac)))
func (w *World) Step()                                                       // one tick, server order: deliver, queue, expire, shop, rate
func (w *World) Score(team int) int64
func (w *World) Submit(team int, a Action) error                             // same validation and debit as ContractService
func (w *World) Cancel(team, contractID int) error
```

- [ ] Write tests with these exact values, then implement until they pass:
  - `Customers(200, 3, 6, 2) == 100`; `Pool(100, 1.5) == 150`; `Willing(150, 20, 60) == 100`; `Willing(150, 40, 60) == 50`; `Willing(150, 60, 60) == 0`; `Willing(150, 61, 60) == 0`.
  - `AllocateStock(7, []int{40, 60})` is `[3 4]`; `AllocateStock(0, …)` all zero; `AllocateStock(500, []int{40,60})` is `[40 60]`.
  - Manual worked example (one zone of 200, two stores rated 3.0, avg list price 20, prices 20 and 40, stock 80 and 50): after `Step`, ratings are `3.013888888…` and `2.981777777…` within 1e-9; revenues 1600 and 2000.
  - `FulfillmentDelta`: served 100% → +0.004; 90% → +0.002; 80% → 0; 50% → −0.015; 0% → −0.04; demanded 0 → 0.
  - Price term is 0 when only one store sold in the zone.
  - `Refund` for `q=10, offer=50, dur=5`, submitted tick 10: QUEUED at tick 12 → 2000; QUEUED at tick 15 → 0; started 11, tick 13 → 1200; started 11, tick 14 → 800.
  - `CostPerDelivered(5,false)==1.25`, `CostPerDelivered(5,true)` ≈ 1.13333, `CostPerDelivered(20,true)` ≈ 1.02222.
  - Contract timeline: submitted tick 10 dur 5 → activates tick 11, deliveries on ticks 12–15, EXPIRED after tick 15; `dur=1` never delivers; delivery is capped by free shelf and the overflow is lost.
  - Queue: two queued contracts for a full drill, offers 19 and 18 → 19 activates; a smaller lower offer activates when the larger does not fit.
  - `MaxDuration` with T=50 → 5; T=19 → 1; T=1800 → 180.
  - `Score` = cash + stock × cheapest list price + Σ `Refund` of QUEUED/ACTIVE.
- [ ] `go test ./twin/ -race` passes. Commit.

### Task 3: Live client — *Sonnet*

**Files:** Create `bot/live/{client,sse,clock,phase,executor}.go` and tests using `httptest`. Start from `playbot/internal/client` (copy, do not import). Use `tools/fixtures/` for decoding tests.

**Consumes:** `agent.Action`, `agent.Bid`, view types from Task 4 (coordinate on names in section 4).

**Produces:**

```go
func NewClient(baseURL, apiKey string) *Client          // all REST calls, integer bodies, Retry-After aware, 1.5 s timeout
func (c *Client) Stream(ctx) <-chan Event               // SSE with backoff reconnect; separate unbounded-safe channels per event kind
type Clock struct{…}                                     // server-time offset + RTT estimate
func (k *Clock) SafeSendTime(deadlineEpochMs int64) time.Time   // deadline − offset − RTTp99 − margin(150 ms default)
func WaitPlaying(ctx, c *Client, lastDeadline time.Time) error   // polls /game/state every 20 ms from lastDeadline − 300 ms
func (e *Executor) Do(actions []agent.Action) []Result  // parallel sends, idempotent reconcile
```

- [ ] Fix the reference bot's type gaps: `AuctionEvent` gains `ZoneNames []string` and `WinOutcome string`; zone in `/game/state` gains `StoreIds []int64`; `LeaderboardEntry` gains `ClassificationStatus`. Test: every fixture decodes with no unknown or zero-valued required field.
- [ ] Auction events and tick events go on separate channels; an auction event is never dropped. Test: 100 auction events sent while the consumer sleeps 200 ms all arrive in order.
- [ ] `Clock`: RTT from 20 timed `GET /teams/me`; offset from `min over rounds of (localReceive − (endsAtEpochMs − roundSeconds×1000))`. Test with a fake server that has a +700 ms skew and 80 ms latency: `SafeSendTime` lands 150–400 ms before the true deadline.
- [ ] `WaitPlaying` returns within 40 ms of the fake server flipping to PLAYING.
- [ ] Review Focus 2: test that killing the SSE connection mid-auction reconnects (backoff 100 ms doubling to 2 s), re-reads `/game/state`, and the consumer sees a consistent open-round set.
- [ ] Review Focus 3: `Executor` tags each `Submit` with a local intent id; on timeout it does not resend until the next `contracts` event shows whether a matching contract (same store, supplier, qty, offer, dur, submitted tick) exists. Test with a fake server that accepts but delays the response past the timeout: exactly one contract exists afterwards.
- [ ] On 429, sleep `Retry-After` then retry once. On 409 `GAME_RESET`, clear local state. Test both.
- [ ] `go test ./live/ -race` passes. Commit.

### Task 4: Agent API and full-game simulator — *Opus*

**Files:** Create `bot/agent/api.go`, `bot/sim/{game,auction,views}.go`, `bot/sim/*_test.go`.

**Consumes:** everything in `twin`.

**Produces:** the `Agent` interface and view types from section 4, and

```go
type Config struct{ Map MapSpec; P twin.Params; Seed int64; LatencyMs []int; Parallel bool } // LatencyMs per agent
type Result struct{ NetWorth []int64; Stores [][]int; AuctionSpend []int64; DNQ []bool; Trace *Trace }
func Run(cfg Config, agents []agent.Agent) Result
func LoadMap(path string) (MapSpec, error)   // JSON emitted by tools/mapgen.py and by a converter for the bundled YAML
```

Auction model: sequential rounds in random store order from `Seed`; each round is stepped in 50 ms slices; each slice calls `OnAuction` for every agent; a bid arrives `LatencyMs[i]` later and is validated exactly as `AuctionService.placeBid` (range, deadline, store cap, must exceed high bid, not already leading, affordable, 500 ms cooldown counting rejected attempts). Closing walks bids high to low and awards the first eligible bidder who can pay. After the last round, PLAYING starts; agents get `OnTick` with `Tick=0`, then `World.Step` and `OnTick` per tick. Actions returned from `OnTick(t)` are applied before `Step` t+1.

- [ ] Test: two scripted agents, one bidding 5000 once, one never bidding → first owns the store, cash 95,000, second is DNQ.
- [ ] Test: leader's second bid is rejected; a bid 1 ms after the deadline is rejected; a third store is refused at the cap; an unaffordable top bid falls back to the next bidder.
- [ ] Test: views never contain rival prices, stock or contracts (reflect over the structs and assert).
- [ ] Test: determinism — same `Seed` and agents give identical `Result`.
- [ ] Benchmark: a 20-agent, 60-store, 1800-tick game with trivial agents runs in under 150 ms. Report the number.
- [ ] Convert the bundled `stores.yaml`/`zones.yaml`/`suppliers.yaml` to `bot/sim/testdata/default.json` and test that it loads with 24 stores, 8 zones, 7 suppliers, capacity 5027.
- [ ] Commit.

### Task 5: Estimators — calibration and rival prices — *Opus*

**Files:** Create `bot/agent/estimator/{calibrate,rivals}.go` and tests.

**Consumes:** `twin`, `TickView`.

**Produces:**

```go
type Calib struct{ DPC, K float64; PlayingTicks int; Confident bool }
func ProbeGameLength(c ContractProber) (maxDur int, err error)        // submits dur=100000, parses "limit of N ticks"; costs nothing
func (c *Calibrator) Observe(obs []StoreObs) Calib                    // StoreObs{Customers []int; Price int64; Sold, StockBefore int}
func (r *RivalEstimator) Update(v TickView) map[int]float64           // store id -> estimated price; also ZoneAvg(zone) float64
```

- [ ] `ProbeGameLength`: parse `Contract duration must not exceed the limit of N ticks`; `PlayingTicks` estimate is `N / MaxContractFrac` (use flags when the organisers announce the real value). Test with the exact error string from `ContractService`.
- [ ] `Calibrator`: maximum-likelihood over the grid `DPC ∈ {1.0, 1.05, …, 2.5}` × `K ∈ {1.5, 1.75, …, 6}` using only observations where `Sold < StockBefore` (not stock-limited); exact match of `Willing` counts as likelihood 1, off-by-n decays. `Confident` once a single grid cell explains ≥3 observations exactly and no other does. Until confident, callers use flags or defaults. Test (Review Focus 1): simulate truth `(1.66, 3)` and `(1.5, 2)` with two stores at different prices; confident and correct within 3 selling ticks.
- [ ] Probe rule exported for the pricing policy: while not confident and we own two stores, price them 4 units apart; with one store, alternate ±2 around the target on consecutive ticks.
- [ ] `RivalEstimator`: for each of our stores, `priceAdj = Δrating − FulfillmentDelta(own demanded, own sold)`. Single-zone store: `zoneAvg = p / (1 − priceAdj/RatingDeltaScale)`. Then for every rival store in our zones solve its price by coordinate descent over integers in `[1, ceil(R)]` minimising squared error between predicted and observed `Δrating` for all stores in the zone component, assuming rivals are fully stocked, warm-started from the last estimate. If `publicStoreVisibility` is on (prices present in `/game/state`), bypass the estimate and read them.
- [ ] Test in the simulator with known truth: 3-store zone, rivals fixed at 38 and 47, all stocked → estimates within ±1 after 2 ticks. With a rival out of stock the estimator must not diverge (estimate clamped, flagged low-confidence).
- [ ] Commit.

### Task 6: Pricing policy (MPC) — *Opus*

**Files:** Create `bot/agent/pricing/{mpc,fallback}.go` and tests.

**Consumes:** `twin`, `estimator.Calib`, `estimator.RivalEstimator`.

**Produces:**

```go
type Params struct{ LambdaScale float64; Horizon int; RivalReact float64; BufferTicks float64 } // defaults 1.0, 0 (=to end), 0.0, 1.0
func (m *MPC) Price(storeID int, v TickView, unitCost float64, stockAtShop int) int64
func StaticPrice(R, unitCost float64) int64   // floor((R+c)/2 + 0.5)
func ParkPrice(R float64) int64               // ceil(R)+1
```

Algorithm for one store per tick:
1. If `stockAtShop == 0` → `ParkPrice`.
2. Build the local world: the store's zones, every owned store in them with public ratings, rival prices from the estimator (default `StaticPrice` when unknown).
3. For each candidate integer `p` in `[ceil(unitCost)+1, ceil(R)]`: compute this tick's exact sales with the twin (capped by `stockAtShop`), profit `(p − unitCost) × sold`, and this tick's rating change for our store and each rival.
4. Value of rating: `λ = LambdaScale × Σ_zones [profitPerCustomerNow × pop × (ΣR − r)/ΣR²] × ticksLeft × headroom`, where `headroom = 0` if the change would be clipped at `MaxRating`/`MinRating`, else 1.
5. Choose `argmax profit + λ × Δrating`. Ties → higher price.
6. Stock-limited case falls out of step 3 (higher `p` sells the same units). Never choose a `p` whose predicted fulfilment is below `FulfillTarget` when a higher `p` avoids it.
7. If `Horizon > 0`, replace steps 3–5 with a rollout of `Horizon` ticks holding all prices constant and score total profit plus `λ` at the horizon end (used by tuning to compare against the one-step rule).

- [ ] Test: no rivals selling in zone (monopoly), default map numbers, `unitCost 20.4` → returns 43 ±1 on every tick (integer rounding of demand can move the exact optimum by one), and the returned price has the highest twin-computed profit of all integer prices.
- [ ] Test: 3-store zone, rivals at 43, T=50: price at tick 2 is between 38 and 42 and is non-decreasing over ticks, reaching 43 by the last tick.
- [ ] Test: same zone, T=1800: price at tick 2 is at least 6 below 43, and rises once our rating hits 5.0.
- [ ] Test: stock 30, willing at 43 would be 70 → chosen price makes willing ∈ [30, 37] (fulfilment ≥ 0.8) and is higher than 43.
- [ ] Test: empty shelf → 67 on Default.
- [ ] Test: last tick with stock on shelf uses `unitCost = cheapest list price` (F3 salvage value) → 42.
- [ ] Fallback (`--safe`): `StaticPrice` with the park rule only. Test it.
- [ ] Benchmark: `Price` for one store in a 6-store component under 2 ms.
- [ ] Commit.

### Task 7: Supply policy — *Opus*

**Files:** Create `bot/agent/supply/{ladder,merit}.go` and tests.

**Consumes:** `twin`, `TickView`, pricing's expected sales for next ticks.

**Produces:**

```go
type Params struct{ BufferTicks float64; OverbidMax int64; MinDur int; CashReserveFrac float64 } // defaults 1.0, auto, 4, 0.1
func (l *Ladder) Plan(v TickView, expectedSales map[int]float64) []agent.Action
func ClearingPrice(suppliers []twin.Supplier, aggregateDemand float64) int64   // list price of the marginal drill
func FirstContractCost(expectedSales float64, offer int64, dur int) int64      // used by the auction reserve
```

Rules:
1. **Duration.** `d = min(MaxDuration, largest d whose cost fits cash × (1 − CashReserveFrac) across all stores)`, at least `MinDur` when affordable. With fewer than 4 ticks left sign nothing new.
2. **Cancel early (F1).** After the tick event `EndTick − 1` of each ACTIVE contract, emit `Cancel`. Exception: if the final tick `T ≤ EndTick − 1` there is nothing to do (F2 values it the same).
3. **Last contract.** When `ticksLeft < d + 2`, choose `d` so that `EndTick ≥ T + 1`.
4. **Renewal with overlap.** Let `E` be the old contract's `EndTick`. Its last delivery (after rule 2) is on tick `E − 1`. Submit the replacement after the tick event `E − 2`: it activates on tick `E − 1` and first delivers on tick `E`. Then cancel the old one after the tick event `E − 1`. Both are ACTIVE during tick `E − 1`, so the drill needs `Cap − Used ≥ Qty` at submit time. If it does not, use the gap schedule: place the replacement on the next-cheapest drill with free capacity, or, if none, cancel the old contract first and bridge the one missing delivery from the buffer.
5. **Quantity.** `Qty = ceil(expectedSales)`, adjusted each renewal so that `stock after shopping ≈ BufferTicks × expectedSales`; never plan a delivery that exceeds free shelf at delivery time (simulate our own shelf forward with the twin).
6. **Drill choice (merit order).** `aggregateDemand = Σ owned stores' expected sales on the map` (estimate rivals with `StaticPrice` and public ratings). `pm = ClearingPrice(...)`. Prefer the cheapest drill with `Cap − Used ≥ Qty`. If a drill cheaper than `pm` is contested (free capacity < our need or we were queued there last time), offer `min(pm, list + OverbidMax)`; `OverbidMax` auto = `pm − list`. Split an order across two drills rather than queue.
7. **Queued handling (Review Focus 4).** A contract still QUEUED after one activation opportunity: keep it if expected wait `< 0.2 × d` ticks (free capacity is opening per `/suppliers`), otherwise cancel and re-place elsewhere.
8. **Tick 0.** `Plan` with `Tick=0` returns the initial contracts for every owned store; the live runner sends them through `WaitPlaying`.

- [ ] Test: steady state, one store, sales 74/tick, drill at 18 with spare capacity, d=5: over 40 ticks no stockout tick, no overflow unit, and realised cost per sold unit ≤ 18 × 1.14.
- [ ] Test: the cancel action is emitted exactly once per contract, on the tick after delivery `d − 2`.
- [ ] Test: T=30; the contract alive at the end has `EndTick ≥ 31`; final `Score` is higher than the same run with exact-fit durations.
- [ ] Test: drill full → order goes to the next drill with space; no QUEUED contract is created.
- [ ] Test (Review Focus 4): forced queue for 2 ticks with buffer 1.0 → pricing receives `stockAtShop == 0` on at most 1 tick and no cancel is issued when d=20; a cancel is issued when the wait estimate is 5 ticks and d=5.
- [ ] Test: shelf 80, sales 74 → no delivery ever overflows.
- [ ] Test: T=19 (max duration 1) → `Plan` returns no contracts.
- [ ] Commit.

### Task 8: Auction policy — *Opus*

**Files:** Create `bot/agent/auction/{value,clearing,ceiling,decide}.go` and tests.

**Consumes:** `twin`, `AuctionView` (remaining store set, owners so far, every team's cash and store count, open round with high bid and deadline, own cash), `supply.FirstContractCost`, `pricing.StaticPrice`.

**Produces:**

```go
type Params struct{ Shade float64; RhoPrior float64; DNQMargin int; MCSamples int; MinSecondStoreFrac float64 } // 0.85, 1.0, 2, 200, 0.25
func StoreProfit(v AuctionView, storeID int, alreadyOwned []int) float64   // Π: marginal profit over the game given stores we own
func ReferencePrices(v AuctionView, profit map[int]float64) map[int]float64
func Ceiling(v AuctionView, storeID int, profit, ref map[int]float64, rho float64) int64
func (d *Decider) OnAuction(v AuctionView) []agent.Bid
```

Rules:
1. **`StoreProfit`.** For each zone of the store: expected rating mass of competitors = Σ ratings of stores already owned by others + `qOwn ×` Σ ratings of stores not yet auctioned, with `qOwn = clamp(open slots of all teams / remaining stores, 0, 1)`; our customers = `pop × r / (r + mass)`. Per-tick profit = `(p* − c) × min(shelf, Σ_z Willing(Pool(customers_z), p*))` with `p* = StaticPrice`, `c = cheapest list × CostPerDelivered(d, true)`. `Π = perTick × (T − 2)`. For a second store, compute the pair's profit minus the first store's profit (same-zone cannibalisation is then automatic).
2. **`ReferencePrices`.** `N` = total open slots among teams with cash > 0. Sort remaining stores by `Π`; `Πm` = `Π` of store ranked `N+1` (0 if none). `surplus_s = max(0, Π_s − Πm)`. `μ = min(1, Σ spendable cash / Σ top-N surplus)`. `ref_s = μ × surplus_s`.
3. **Market tracking.** `rho` = exponentially weighted mean (weight 0.3) of `winningBid / ref` over closed rounds with a winner and `ref > 0`, clamped to [0.1, 3], prior `RhoPrior`.
4. **`Ceiling`.** Monte-Carlo `MCSamples` random orders of the remaining stores; in each, later stores sell to rivals at `min(rho × ref, richest eligible rival's cash)`; our best later surplus is `max(0, Π_t − that price)` for the best `t` we could afford. `ceiling = Π_s − mean(best later surplus)`, then capped at `cash − reserve`, where `reserve = Σ FirstContractCost` for stores we own plus this one at `MinDur`.
5. **Second store.** Bid only if its marginal `Π ≥ MinSecondStoreFrac ×` first store's `Π` and ceiling > 0.
6. **Amount.** `amount = min(ceiling, guaranteedWin, max(highBid + 1, Shade × ceiling))` where `guaranteedWin = 1 + max cash among rivals that have an open slot` (F7). If `amount ≤ highBid`, do not bid.
7. **Timing (F8).** Emit the bid only when `now ≥ SafeSendTime(deadline)`; one attempt per round. Never bid while leading.
8. **DNQ guard.** `M = roundsAfterThisOne − Σ rivals' open slots (rivals with cash ≥ minBid)`. While we own nothing and `M < DNQMargin`: must-win mode — `amount = min(cash − reserve(MinDur), max(guaranteedWin, highBid + 1))`, first attempt at `deadline − 3 s` (or immediately in rounds shorter than 4 s), re-bid after each cooldown while outbid. If must-win mode is entered on the last round, bid `cash − 1`.
9. **Free pickups.** If we have an open slot, `highBid == 0` and `Π_s > 0` near the deadline, bid `minBid`.

- [ ] Test: `StoreProfit` on the PDF's four-store picture (zones D 300, A 200, B 100, C 50) with all stores owned ranks D > B > A = C.
- [ ] Test: `ReferencePrices` with 6 stores, 2 teams × 2 slots, T=50 → the two lowest-`Π` stores have ref 0 and `μ = 1`; same map with T=1800 → `μ < 1` and Σ ref of top 4 equals total spendable cash ±1.
- [ ] Test: `guaranteedWin` — rivals with open slots hold 12,000 and 30,000, ceiling 80,000, high bid 5,000 → amount 30,001.
- [ ] Test: no bid is emitted before `SafeSendTime`; none while leading; at most one per round outside must-win mode.
- [ ] Test (Review Focus 5): 8 agents × 2 slots, 10 stores, all rivals are "wait then bid everything in the last 6 rounds" → over 200 seeds our DNQ count is 0.
- [ ] Test: store famine, 8 teams and 6 stores, rivals Maniac → DNQ rate is reported; assert we never end with cash < reserve after winning.
- [ ] Test: simulated latency 300 ms with 80 ms jitter → 0 `ROUND_EXPIRED` rejections over 500 rounds.
- [ ] Fallback (`--safe`): Economist rule from `hackitall1.md` (ceiling `0.4 × Π`, smallest raises, DNQ guard from rule 8). Test it.
- [ ] Commit.

### Task 9: Opponent zoo and map generator — *Sonnet*

**Files:** Create `bot/agent/zoo/{naive,baseline,economist,sniper,ratingbuilder,supplyhog,maniac,dumper,cheapskate,tierurgency}.go`, `tools/mapgen.py`, tests.

**Consumes:** `Agent` interface, `twin`.

- [ ] Implement each opponent as an `Agent` exactly as specified in `hackitall1.md` section 6 (rows 1–7 plus maniac and dumper), `naive` as a port of `playbot/internal/strategy/naive.go` (including its bugs, with `ContractDur` clamped to the cap so it trades), and `tierurgency` as specified in `SpiceRush_Strategy_Validation.pdf` section 6 (f0 0.4, fmax 0.9, `K = 3 + Z/2`, snipe at 1.5 s).
- [ ] Each opponent takes a `jitter` seed that perturbs its numeric parameters ±15% so tournaments do not overfit one fixed rival.
- [ ] Test: each zoo agent completes a 50-tick Default game in the simulator without error and ends with net worth > 0.
- [ ] `tools/mapgen.py --players N --seed S --out DIR [--preset NAME]`: reproduce the generator parameters in F13 (stores = 3N, zones ≈ 3N/4 × 1.27 so stores-per-zone ≈ 4 with 21% two-zone stores, population 335N ±37%, 7 suppliers at 22 ±20% with total capacity = 1.13 × population × dpc, shelf = 45% of a store's share of zone max demand, clamp ≥ 40). Emit both the server ZIP (`map.yaml`, `stores.yaml`, `zones.yaml`, `suppliers.yaml`) and the Go sim JSON.
- [ ] Presets from `hackitall1.md` section 7: `default`, `competition` (20 players), `drought` (capacity × 0.15), `famine` (8 teams, 6 stores), `glut`, `bigzone`, `tinyshelves` (40–80), `spread` (one drill at 6, rest 30–40), `duel`.
- [ ] Test: `--players 8 --preset default` statistics are within 15% of the bundled map (24 stores, population 2680, capacity 5027); the ZIP uploads to a local server with HTTP 200.
- [ ] Commit.

### Task 10: Cross-check simulator against the real server — *Sonnet*

**Files:** Create `tools/liverun.py`, `tools/crosscheck.py`, `bot/cmd/replay/main.go`.

- [ ] `liverun.py`: create N teams (`/admin/teams/named-bulk`), init + publish a game with given settings and map, start N bot processes (`go run ./cmd/bot --agent NAME --api-key …`), `start-auction`, poll `/admin/game/{id}/status` until finished, save `/admin/game/{id}/results` and each bot's JSONL log. Supports `--port` so several servers run in parallel.
- [ ] `cmd/replay`: read one game's logs (auction outcome, every price/contract/cancel action with its tick) and replay those actions through `twin.World`; print per-tick cash, stock and rating per store.
- [ ] `crosscheck.py`: compare the replay with the server's per-tick `market` and `tick` events. Pass = every store's stock and every team's cash identical on every tick, ratings equal within 1e-9.
- [ ] Run on 3 games (Default map, 4 zoo bots, 50 ticks). Expected: `CROSSCHECK PASS` three times. Any mismatch is a twin bug: report the first differing tick and field to the Task 2 owner.
- [ ] Commit.

### Task 11: Compose the bot and the live entry point — *Opus*

**Files:** Create `bot/agent/twinbot.go`, `bot/cmd/bot/main.go`, tests.

**Consumes:** Tasks 3, 5, 6, 7, 8.

- [ ] `TwinBot` implements `Agent`: `OnLobby` builds maps name→id and precomputes `StoreProfit`; `OnAuction` delegates to `auction.Decider` and returns `SetPrice(ParkPrice)` for any store just won; `OnTick` runs estimator → pricing (expected sales) → supply → pricing (final prices given planned stock), returning cancels first, then submits, then prices.
- [ ] `cmd/bot` flags: `--server`, `--api-key`, `--agent` (twin or any zoo name), `--ticks`, `--dpc`, `--k`, `--params file.json`, `--safe`, `--log file.jsonl`. Startup: `GET /teams/me`, open stream, read state, probe game length when PLAYING allows, refuse to start a second instance on the same key (lock file).
- [ ] JSONL log per decision: tick, observation digest, chosen action, predicted sales and rating, and next tick the realised values with the prediction error. A prediction error above 2 units on unconstrained sales logs `MODEL_MISMATCH` and triggers recalibration.
- [ ] Final-round sequence: when rounds seen == store count, arm `WaitPlaying` at the last deadline and send the tick-0 contracts the moment PLAYING is observed.
- [ ] Test in the simulator: TwinBot vs 7 `naive` on Default, 50 ticks, 20 seeds → wins every game and has 0 stockout ticks after tick 2.
- [ ] Test on the real server via `liverun.py`: 1 TwinBot + 3 zoo bots, 50 ticks at 2000 ms and again at 500 ms → first delivery arrives on tick 2 in both, no 4xx other than expected auction rejections, crosscheck passes.
- [ ] Commit.

### Task 12: Tournament and tuning harness — *Sonnet* builds, *Opus* reads the results

**Files:** Create `bot/cmd/tourney/main.go`, `bot/cmd/tune/main.go`, `tools/charts.py`.

- [ ] `tourney --maps DIR --fields mixed,smart,self --games N --ticks 50,300,1800 --dpc 1.5,1.66 --seed S --out results.csv`. Fields: `mixed` = candidate + jittered zoo; `smart` = candidate + 7–19 Economists/TierUrgency; `self` = candidate against copies of itself with one alternative-parameter copy. Seat order shuffled per game. Runs games in parallel across cores.
- [ ] CSV row per (game, agent): map, field, ticks, seed, agent, net worth, rank, stores won, auction spend, stockout ticks, overflow units, units sold, mean price, DNQ.
- [ ] Paired comparison: candidate A and B play the same seeds and seats; report mean net-worth difference with a bootstrap 95% interval and DNQ counts.
- [ ] `tune`: random search then successive halving over `auction.Params`, `pricing.Params`, `supply.Params` (start: 64 configurations × 30 paired games, keep the top quarter, double the games, repeat 3 times). Objective: mean net worth summed over a 3-game series drawn from maps `competition`, `drought`, `famine` and tick counts {50, 300, 1800}; any DNQ disqualifies the configuration. Writes `params.best.json`.
- [ ] `charts.py`: net worth by agent and map (bar), price and rating trajectories for one game, auction price paid ÷ `Π` by round. PNGs for the pitch.
- [ ] Commit.

### Task 13: Tune, decide, harden — *Opus* (analysis), *Sonnet* (runs and runbook)

- [ ] Run the experiments below and write the outcome of each as one line in `docs/superpowers/plans/results.md` (number, interval, decision):
  1. Cancel-early on vs off (expect about +10% supply cost saving at d=5).
  2. MPC `LambdaScale` ∈ {0, 0.5, 1, 2} at T=50, 300, 1800.
  3. Auction: Twin ceiling vs Economist 0.4·Π vs TierUrgency, on `competition` and `famine`.
  4. `Shade` ∈ {0.6 … 1.0}; single late bid vs incremental raising.
  5. Overbid on contested drills: `OverbidMax` 0 vs auto, on `drought`.
  6. `BufferTicks` ∈ {0, 0.5, 1, 2}.
  7. Self-play: does TwinBot against 19 copies still beat the Economist seat? If the rating race collapses margins in self-play at T=1800, cap `LambdaScale` at the value that maximises the *field-average-robust* score and record it.
- [ ] Freeze `params.best.json`; `--safe` remains the fallback.
- [ ] Soak: 20 consecutive real-server games through `liverun.py` with random SSE kills and 5% injected request timeouts. Pass = 0 crashes, 0 DNQ, 0 duplicate contracts.
- [ ] Write `docs/RUNBOOK.md`: pre-round checklist (URL, key, `--ticks/--dpc/--k` from the announcement, laptop on power, backup network), what to read in the log during a round (`MODEL_MISMATCH`, rho, queue events), and the two allowed between-round changes (swap params file, toggle `--safe`).
- [ ] Commit.

### Task 14 (only if ZONE_PARALLEL is announced): parallel-batch auction — *Opus*

**Files:** Create `bot/agent/auction/parallel.go`, extend `bot/sim/auction.go` with batch closing (rounds close in descending high bid, ties by earliest leading bid; cash and slots are not reserved).

- [ ] Detect the mode by seeing more than one OPEN round at once.
- [ ] Policy: compute ceilings for every store in the batch; bid at the safe time on the `openSlots` stores with the highest `ceiling − expected price`, plus one backup only if `cash ≥` the sum of our two highest bids plus reserve; never place bids whose worst-case award set breaks the reserve.
- [ ] Test: with 3 bids and 2 slots, the two awards are the ones with the highest round high bids, and cash after both ≥ reserve in every permutation.
- [ ] Commit.

---

## 7. Who runs what

| Session model | Tasks | Why |
|---|---|---|
| Opus | 2, 4, 5, 6, 7, 8, 11, 13 (analysis), 14 | Exact arithmetic, optimisation and money-spending logic; a subtle error loses every tick. |
| Sonnet | 0, 1, 3, 9, 10, 12, 13 (runs, runbook) | Well-specified plumbing, tooling and scripted verification. |

Three people can run waves in parallel: one owns twin → sim → composition (2, 4, 11), one owns policies (5, 6, 7, 8), one owns tooling and evidence (0, 1, 3, 9, 10, 12). A person other than the task's owner reviews any diff that bids, signs or cancels.

## 8. Open questions for the organisers (ask before Sunday)

1. `playingTicks` and `tickIntervalMs` for the three rounds.
2. `demandPerCustomer` and `demandElasticityK`.
3. Number of teams and stores; SEQUENTIAL or ZONE_PARALLEL.
4. Whether `publicStoreVisibility` or `exposeQueuedDemand` is on.
5. Whether the same map is used in all three rounds.
