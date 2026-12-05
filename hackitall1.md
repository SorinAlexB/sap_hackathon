# SpiceRush Bot — Team Plan

Our autonomous bot for **The Spice Rush** (HackITall 2026). The bot bids for stores, signs supplier contracts and sets prices on its own. The score is **net worth at the end of each round**, and the three rounds add up to the final total.

Upstream repo (server, reference bot, manual): https://github.com/lmarsanu/SpiceRush

---

## 1. Tech choices

| Part | Language | Why |
|---|---|---|
| Bot | **Go** | The reference bot already has a working event-stream client, reconnects and game state. The compiler catches small mistakes in AI-written code before a live round, goroutines make auction timing simple, and it builds to one file that runs on any laptop. |
| Offline simulator (stretch goal) | **Go** | Fast enough for thousands of games; can share code with the bot. |
| Tournament runner, map generator, charts | **Python** | Side tools that can't break a live game; pandas and matplotlib for the pitch charts. |

---

## 2. How the game works (short version)

Story names map to API names: house = team, outpost = store, drill = supplier, tribe = zone. There is one product, `PRODUCE / STANDARD`.

### Score

```
net worth = cash
          + units on shelves × cheapest supplier list price on the map
          + refund value of QUEUED/ACTIVE contracts (80% of what's left)
```

- Money paid for a store is gone for good; stores are not assets.
- **Winning no store in a round (DNQ) is a disaster.** The final standings use each team's *worst* classification across the 3 rounds, and DNQ ranks below every unclassified team.
- The top 7 give a pitch, which counts for 30% of the final score.

### Phases

`LOBBY → AUCTION → PLAYING → FINISHED`

- **LOBBY:** call `GET /teams/me`, open `GET /stream`, and read the map (`GET /game/state`, `GET /stores/{id}`, `GET /suppliers`).
- **AUCTION:** each store is auctioned once. Defaults: 10 s rounds, at most 2 stores per team, 500 ms between bids, integer bids above the current high bid, no raising while you lead, and deadlines never get extended.
- **PLAYING:** the simulation runs in ticks (2 s by default).
- **FINISHED:** the score is frozen.

### One tick, in order

1. Deliveries from ACTIVE contracts arrive. Anything that doesn't fit on the shelf is destroyed.
2. Queued contracts that ran out of time expire. Waiting contracts activate, highest offer first, but only if the whole quantity fits.
3. ACTIVE contracts that reached their end expire.
4. Customers shop.
5. Ratings update.
6. Scores update, and the server broadcasts events.

### Contracts

```
POST /contracts { supplierId, storeId, quantityPerTick, offeredPrice, durationTicks }
cost = offeredPrice × quantityPerTick × durationTicks   (charged immediately)
```

- `offeredPrice` must be at least the list price; offering more only helps your place in the queue.
- `durationTicks` can be at most 10% of the game length (5 ticks in a 50-tick game).
- `endTick = submit tick + duration` is fixed when you sign. Delivery starts the tick **after** activation, so a d-tick contract delivers **at most d − 1 times**.
- Cancelling refunds 80% of the unused part. A queued contract that expires refunds 0.

### Customers

```
customers     = zonePopulation × yourRating / (sum of ratings of OWNED stores in the zone)
R             = 3 × average supplier list price        (reservation price, ≈ 65.6 on Default)
maxDemand     = customers × 1.5
willingDemand = maxDemand × (1 − price / R)
sold          = min(willingDemand, stock)
```

A store that serves several zones has one shared shelf, split between the zones in proportion to willing demand. Unowned stores get no customers.

### Ratings

Ratings start at 3.0 and stay between 0.5 and 5.0.

- **Fulfillment:** serving 100% of willing demand gives +0.004 per tick; serving 0% gives −0.04. Running out hurts 10× more than perfect service helps.
- **Price:** pricing 20% under the zone's average selling price gives +0.01 per tick. This only applies when at least 2 stores sold in that zone that tick.

---

## 3. Economics the bot is built on

- **Real unit cost** c = list price × d / (d − 1). On Default with 5-tick contracts, the 18 supplier really costs 22.5 per delivered unit. Always use the maximum duration, and sign the next contract 1 tick before the current one ends.
- **Profit-maximizing price:** p = (R + c) / 2 ≈ 44 on Default. (The manual's R/2 maximizes revenue, not profit.)
- **When stock is short:** p = R × (1 − stock / maxDemand). You sell the same units at a higher margin, and it isn't counted as a stockout.
- **Store value for the auction:**

```
ownedShare    = min(1, teams × maxStoresPerTeam / totalStores)
rivalsInZone  = storesInZone × ownedShare
customers     = sum over the store's zones of population / max(1, rivalsInZone)
profitPerTick = demandPerCustomer × customers × (R − c)^2 / (4 × R)
maxBid        = profitPerTick × ticksLeft × safetyFactor   (keep cash for contracts)
```

  - `storesInZone` comes from `zones[].storeIds` in `GET /game/state`, available in LOBBY.
  - The team count comes from `lobbyTeams` in `GET /game/state` during LOBBY.
  - Start `safetyFactor` around 0.3–0.5 and tune it with tournaments.

- **End of game:** leftover stock is valued at the cheapest list price, so stock bought from expensive suppliers loses value. In the last ticks rating no longer matters, so price to sell off stock.

---

## 4. Bot architecture

- **Three swappable parts:** `AuctionPolicy`, `SupplyPolicy`, `PricingPolicy`, chosen by flags or a JSON config.
- **One decision-maker, many senders.** One goroutine makes all decisions, because cash, store slots and supplier capacity are shared. HTTP requests then go out in parallel (`errgroup`).
- **The auction has its own goroutine and a timer for each open round,** so snipes fire on time. All bids go through one sender, because the 500 ms wait between bids applies to the whole team.
- **In LOBBY, precompute each store's value** into `map[storeName]*StoreInfo`. Auction events carry only the store name, so also keep a name → ID map. Recompute the parts that change on every auction event.
- **Run with `go run -race`** while developing.

```go
type StoreInfo struct {
    ID            int64
    Name          string
    Shelf         int
    Zones         []string
    EstCustomers  float64
    ProfitPerTick float64
    MaxBid        int64
}
```

### Fixes needed in the reference bot

- **Contracts get rejected in the default game:** it asks for 20 ticks when the cap is 5.
- **It signs only one contract in total,** because it dedupes by product category.
- **It only stocks its first store, and stops bidding after one win.**
- **It bids a flat 30% of cash.**
- **It prices once at 1.2 × list price,** which is at or below the real unit cost.
- **The Go types are missing fields:** add `ZoneNames`/`WinOutcome` to `AuctionEvent` and `StoreIds` to the zone struct.
- **Auction events and ticks share one channel that holds a single item,** so signals can be dropped or late.

---

## 5. Team split

| Person | Owns | Why |
|---|---|---|
| **A** (most experienced) | Shared interfaces and log format (first 1–2 h), v1 bot, supply logic, pricing, end of game | Hardest part: bugs here quietly lose money every tick. |
| **B** | Store valuation, sniping (clock difference, request delay), the no-store fallback, reliability (reconnects, Retry-After, timeouts, game-length flag); simulator as a stretch goal | Self-contained and less work than A's part, so B has time for the simulator. |
| **C** | Tournament runner, map generator, opponent bots, CSV charts, pitch material | Essential, but can't break the live bot. |

### Timeline

| Phase | Goal |
|---|---|
| 0–4 h | Interfaces, v1 bot, valuation, runner. **Checkpoint 1:** v1 plays full games through the runner. |
| 4–12 h | Supply and pricing variants, sniping, reliability, maps, opponents. **Checkpoint 2:** all bots × all maps, keep the top 2–3. |
| 12–20 h | Tuning, end-of-game logic, simulator or parameter sweeps, charts. |
| 20–25 h | **Feature freeze.** Only setting changes and bug fixes. Sunday checklist and pitch draft. |

### Rules

- One owner per module and one git branch each. Merge at every checkpoint. Main must always build and play a full game.
- Someone else reviews any AI-written code that spends money: bids, contracts, cancellations.
- A `--safe` flag falls back to plain v1 behaviour.

---

## 6. Bots to compare

| Bot | Auction | Supply | Pricing | Tests |
|---|---|---|---|---|
| 1 Baseline | 5% of cash on the first 2 stores | Cheapest, list price, fixed 40/tick | Fixed (R + c)/2 | Yardstick |
| 2 Economist | Up to 0.4 × value, smallest raises, fallback | Recent sales + buffer, limited by shelf; cancel stuck queued contracts | (R + c)/2; stock-matched when short; ≥ R before first stock; sell-off at the end | Main candidate |
| 3 Sniper | One bid ~1.5 s before the deadline; prefers late rounds | = Economist | = Economist | Timing vs value |
| 4 Rating Builder | = Economist | = Economist, but serve ≥ 90% | 10–15% under zone average for the first 40% of the game, then raise | Customer share vs margin |
| 5 Supply Hog | Up to 0.6 × value, biggest stores | List + 2–3, 2–3 suppliers, shelves ~70% full | ~10% under (R + c)/2 | Scarce supply |
| 6 Learner (optional) | = Economist | Follows sales | Tries prices at −20…+20% and keeps the best | Unfamiliar maps |
| 7 Cheapskate (optional) | Minimum bids on late stores | Small contracts | = Economist | Not overpaying |

**Opponents (not candidates):** the reference bot, a **dumper** that prices at cost, and a **maniac** that bids high on everything.

---

## 7. Test maps and settings

A map is a ZIP containing `map.yaml`, `stores.yaml`, `zones.yaml` and `suppliers.yaml`, uploaded through `POST /admin/map/upload`.

| # | Map | Example numbers | Tests |
|---|---|---|---|
| 1 | Default | 24 stores, population 2,680, supply ~5,000/tick | Baseline |
| 2 | Competition-sized | 20 teams, ~60 stores, ~6,700 population, settings from `generation.json` | Closest to Sunday |
| 3 | Supply drought | Supplier capacity ~15% of Default | Queues, offers above list price |
| 4 | Store famine | 8 teams, 6 stores | No-store fallback, overpaying |
| 5 | Store glut + monopolies | 48 stores, 16 zones of 1–3 stores | Finding the best zones |
| 6 | One big zone + hubs | Zone of 2,000 with 8 stores; stores serving 3–4 zones | Valuing multi-zone stores |
| 7 | Tiny shelves | Shelves 40–80 | Overflow, order sizing |
| 8 | Big price spread | One supplier at 6, the rest at 30–40 | Cheap-supply fights, end-of-game stock value |
| 9 | Duel | 1 zone, 2 stores, 2 teams | Price wars |

**Settings to vary:**

- **Long game (1800 ticks at 500 ms).**
- **Short game (20 ticks).** At 19 ticks or fewer, contracts are capped at 1 tick and can never deliver, so the bot must sign nothing.
- **Starting cash of 20,000.**
- **1-second auction rounds, and the zone-parallel auction.**
- **k = 2 or 5.**

### Comparison method

- **Mixed field:** the 5 core bots + the 3 opponents. **Smart field:** 1 candidate against 7 Economists.
- **Run each map at least 5 times,** shuffling which bot gets which team key.
- **Metrics:** mean and worst rank, mean net worth, rounds with no store (must be 0), auction spending, overflow, ticks out of stock.
- **Pick the winner using maps 2, 3 and 4,** then check it on the rest.
- **Automate it all through the admin API:** `/admin/teams/named-bulk` → `/admin/game/init` → `publish` → start bots → `start-auction` → poll status → `/admin/game/{id}/results`. Run several servers on different ports in parallel.

---

## 8. Be careful

- **Set a price as soon as you win a store.** A store with no price sells for 0.
- **Price at or above R until your first stock arrives,** to avoid the stockout penalty.
- **Sign contracts the moment PLAYING starts.** Don't wait for the first `tick` event.
- **Deliveries beyond the shelf are paid for and destroyed.**
- **Cancel queued contracts that can't activate before their `endTick`.**
- **Send only JSON integers.** Round computed prices before sending.
- **Don't hardcode the map.**
- **The game length isn't in the API.** Pass it as a flag. To confirm it during play, an over-limit contract returns "must not exceed the limit of N ticks" and costs nothing.
- **Auction deadlines are server time.** Measure the difference with your laptop clock before sniping.
- **A request that timed out may have succeeded.** Check the `contracts` event before resending.
- **Only one event stream per key;** a second connection kicks the first. Streams expire after 30 minutes, so reconnect with backoff, and honour `Retry-After`.

### Sunday checklist

- [ ] Server URL and team key configured; identification and event stream confirmed in LOBBY
- [ ] Game length flag set from the organizers' announcement
- [ ] Laptop on power, sleep disabled, backup network ready
- [ ] A watches logs and decides between-round changes; B is ready to restart; C notes rival behaviour
- [ ] After each round: save results and logs, adjust settings, reconnect for the next lobby
