# Handoff to Sonnet: what is built, what you build next

Read this file first, then the plan at `docs/superpowers/plans/2026-12-05-spicerush-winner-bot.md` (sections 1, 2 and your task blocks). This file overrides the plan where they differ.

Work in this repo on branch `twin-bot`. Commit after each task with the trailer the session gives you. Never push, never touch `main`, `playbot/` or `game-server/`.

## 1. Environment

- Go 1.27 (module `spicerush` in `bot/`, standard library only). Run tests with `cd bot && go test ./... -race`.
- Java is keg-only. Before any Maven or server command:
  `export JAVA_HOME=/opt/homebrew/opt/openjdk@25 PATH=/opt/homebrew/opt/openjdk@25/bin:$PATH`
- Start the server with `cd game-server && mvn spring-boot:run "-Dspring-boot.run.profiles=local"`. It is up in about 12 s at `localhost:8080/health`. The admin secret is `changeme-local`; seeded team keys are in README section 2.
- Running the server rewrites the tracked file `game-server/logs/game-server.log`. Never commit it: `git checkout game-server/logs/game-server.log && rm -f game-server/logs/*.gz`.

## 2. What is done (Opus)

| Plan task | Where | Status |
|---|---|---|
| 0 toolchain | `bot/`, `tools/` | done |
| 1 live fact check | `tools/verify_facts.py`, `tools/fixtures/` | done: `ALL FACTS HOLD` |
| 2 exact server arithmetic | `bot/twin/` | done, tested against the manual's worked example and live-server numbers |
| 4 agent API + simulator | `bot/agent/api.go`, `bot/sim/` | done; 20 teams × 1800 ticks runs in about 9 ms |
| 5 estimators | `bot/agent/estimator/` | done: demand calibration, rival price inference, `ParseDurationLimit` |
| 6 pricing | `bot/agent/pricing/` | done |
| 7 supply | `bot/agent/supply/` | done |
| 8 auction | `bot/agent/auction/` | done; sequential auction only |
| 11 composed bot | `bot/agent/twinbot/` | done as an `Agent`. **The live entry point `cmd/bot` is yours (see Task 3+11L below).** |
| 9 (part) | `bot/agent/zoo/simple.go` | `Naive` (reference bot) and `Economist` (team baseline) only |

Verified live-server facts (F1–F12 in the plan) and measured behaviour you must rely on:

- Cancelling an ACTIVE contract right after its second-to-last delivery refunds 1.6 ticks of cost (q10 × 18 × 5 → refund 288). The bot does this on purpose.
- A bid above your balance returns `400 {"code":"INSUFFICIENT_FUNDS"}`.
- `GET /leaderboard` during AUCTION shows every team's current `balance`.
- Equal contract offers activate in submission order.
- An empty shelf priced at or above R (67 on Default) keeps its rating unchanged; at a low price it loses 0.04 per tick.
- Over-long durations return `400 {"error":"Contract duration must not exceed the limit of N ticks"}` with no charge.
- Tick 1 arrives 250–1000 ms after the last auction round closes (tick interval 1000 ms). Tick-0 contracts must be sent inside that window.

Simulation results, Default map, seat shuffled:

| Field | Ticks | Wins | No-store rounds |
|---|---|---|---|
| 7 `Naive` | 50 | 20 of 20 | 0 |
| 7 `Economist` | 50 | 20 of 20 | 0 |
| 7 `Economist` | 300 | 19 of 20 | 0 |
| 7 `Economist`, true demand 1.66 but bot told 1.5 | 50 | 10 of 10 | 0 |
| 7 copies of itself | 300 | 2 of 8 | 0 |
| late-bidding hogs, 10 stores for 16 slots | 50 | n/a | 0 of 200 seeds |

## 3. Interfaces you consume (do not change them; ask Opus if you need to)

```go
// bot/agent/api.go: views use DENSE indices 0..n-1 for stores, zones, suppliers and teams.
type Agent interface {
    Name() string
    OnLobby(v WorldView)
    OnAuction(v AuctionView) ([]Bid, []Action) // Actions are SetPrice only (park price on newly won stores)
    OnTick(v TickView) []Action               // Tick 0 = PLAYING just started; then once per tick
}
// Action.Kind: agent.SetPrice (Store, Price) | agent.Submit (Store, Supplier, Qty, Price=offer, Dur) | agent.Cancel (ContractID)

// bot/agent/twinbot
func DefaultParams() twinbot.Params                   // JSON-serialisable; load --params files into this
func New(name string, p twinbot.Params, seed int64) *twinbot.Bot
bot.Log = func(kind string, fields map[string]interface{}) // optional decision log (write JSONL)

// bot/sim
func LoadMap(path string) (sim.MapSpec, error)  // JSON: {"name","stores":[{"name","shelf"}],"zones":[{"name","pop","stores":[storeIdx]}],"suppliers":[{"name","price","cap"}]}
func Run(cfg sim.Config, agents []agent.Agent) sim.Result   // NetWorth, Stores, AuctionSpend, DNQ, Stats, Closed, Trace

// bot/agent/estimator
func ParseDurationLimit(msg string) (int, bool)
```

`bot/sim/testdata/default.json` is the bundled map in this format. `bot/agent/twinbot/twinbot_test.go` shows how to run fields of agents.

## 4. Your tasks, in this order

### Task 3 + 11L: live client and `cmd/bot` (most important; the bot cannot play without it)

Do plan Task 3 as written. Put the live adapter that turns server state into views in `bot/live/adapter.go`, and the entry point in `bot/cmd/bot/main.go`. The adapter rules:

1. **Lobby.** Call `GET /teams/me`, then open the SSE stream. Read `GET /game/state` for stores, zones (with `storeIds`, `population`) and `auctionSettings`. Read `GET /stores/{id}` for each store's `shelfCapacity` and `GET /suppliers`.
   - Map server ids to dense indices by sorting ids ascending. Map store names to indices too, because auction events carry `storeName` only.
   - Teams come from `teamDisplayNames` keys, sorted by name. `Me` is the index of our `teamName`.
2. **Params.** Start from `twin.DefaultParams()`. Fill `MaxStoresPerTeam`, `BidCooldownMs`, `RoundSeconds`, `MinBid`, `MaxBid` and `StartingBalance` from `auctionSettings`.
   - `PlayingTicks`, `DPC`, `K` and `TickMs` come from flags `--ticks` (required), `--dpc` (1.5), `--k` (3) and `--tick-ms`.
   - The bot calibrates DPC and K itself during play.
   - Confirm `--ticks` at tick 0 with an over-long contract and `ParseDurationLimit`. Log a loud warning if `limit / 0.1` disagrees with the flag.
3. **AuctionView**, rebuilt on every SSE event and every 50 ms while a round is open:
   - `Open`: rounds with status OPEN. `ID` = roundId, `Store` = index of `storeName`, `HighBid` = `currentHighBid`, `Leader` = index of `currentLeader` or -1, `MsLeft` = `endsAtEpochMs` − estimated server now.
   - `Remaining`: stores never seen in any auction event and still unowned.
   - `Closed`: from CLOSED events. Read the winner from store ownership in `GET /game/state`, not from `currentLeader`, which is wrong on `FALLBACK`. `Price` = `currentHighBid` when `winOutcome` is `HIGH_BIDDER`. For `FALLBACK`, use the winner's balance drop on the leaderboard.
   - `Teams[i].Cash`: poll `GET /leaderboard` every 500 ms during AUCTION. `Teams[i].Stores` comes from ownership.
   - `SafeMs` = RTT p99 + 150.
   - Send every returned bid immediately through the single bid sender, which respects the 500 ms cooldown and never retries a 4xx.
4. **Tick 0.** From 300 ms before the last round's deadline, poll `GET /game/state` every 20 ms. The moment the phase is PLAYING, build a TickView with `Tick=0` and send its actions.
5. **Each tick.** The server sends `tick`, `zone-stats`, `market`, `contracts` in that order. Build the TickView when the `contracts` event following a `tick` arrives, or 200 ms after the `tick` event, whichever is first.
   - `Mine`: `Stock` = `usedShelfSpace`; `Price` = the last price we set.
   - `Stores`: ratings and owners from `zone-stats`.
   - `Suppliers`: `Used` from one `GET /suppliers` per tick.
   - `Teams`: cash and revenue from the tick leaderboard.
   - `Contracts`: map to `twin.Contract{ID: contractId, Supplier, Store (dense), Qty, Offer, Dur, End: endTick, Submitted: endTick-durationTicks, Start: startTick or -1, Status: Queued/Active}`. `ID` stays the server contract id; the bot only echoes it back in `Cancel`.
6. **Actions.** Translate dense indices back to server ids. Send cancels first, then submits and prices, in parallel. Apply the idempotency rule from plan Task 3 to submits.
7. **Shutdown and logging.** Stop on phase FINISHED. Write `--log file.jsonl` lines from `bot.Log`, plus every request and response status.

Acceptance:
- Run `liverun`-style: 1 twin bot plus the reference `playbot` on other keys (`cd playbot && go run ./cmd/bot --api-key beta-key-00000000200000000000000 --contract-dur 5`), 50 ticks at 2000 ms and at 500 ms. The bot wins a store, the first delivery lands on tick 2, there are no unexpected 4xx, and the game finishes cleanly.
- Report net worths.

### Task 9: rest of the opponent zoo and `tools/mapgen.py`

Do it as in the plan. Add the new agents in `bot/agent/zoo/` beside `simple.go`, and do not change `Naive` or `Economist`. `TierUrgency` follows the strategy PDF, section 6.

### Task 10: simulator vs real server cross-check

Do it as in the plan. If stock or cash ever differ, report the first differing tick and field and stop. Do not change `bot/twin/` yourself; that is Opus's code.

### Task 12: tournament and tuning harness

Do it as in the plan, in `bot/cmd/tourney` and `bot/cmd/tune`. The tunable numbers are the fields of `twinbot.Params` (auction, pricing and supply params). Write the best found to `bot/params.best.json`.

### Task 13 (runs only): soak test and runbook

Run the soak test and write `docs/RUNBOOK.md`. Then hand the tournament CSVs back to Opus for the analysis part of Task 13.

## 5. Rules

- Do not edit `bot/twin/`, `bot/agent/{auction,pricing,supply,estimator,twinbot}/` or `bot/agent/api.go`. If something there looks wrong or blocks you, write it under "Questions for Opus" below with a failing test or log excerpt.
- Every money-spending path (bid, contract, cancel) must be covered by a test that runs without the network.
- Keep `go test ./... -race` green before every commit.

## 6. Known open items (Opus)

- About 1,000 units of shelf overflow per 300-tick game against Economists; to be tuned (`supply.Params.BufferTicks`, `DurCap`).
- In self-play, copies split wins evenly; pricing aggressiveness (`pricing.Params.RivalWeight`, `Horizon`) needs tournament tuning at 1800 ticks.
- ZONE_PARALLEL auctions are not supported (plan Task 14); only build that if the organisers announce it.

## 7. Questions for Opus

(Sonnet: add items here.)
