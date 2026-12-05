# Competition-day runbook

For whoever sits at the laptop during the rounds. Everything here was tried on the local server; the
commands are copy-paste. The bot is `bot/cmd/bot`; the plan and the design are in
`docs/superpowers/plans/2026-12-05-spicerush-winner-bot.md` and `SONNET_HANDOFF.md`.

## 0. Once, before the event

```bash
cd bot && go build -o ../bin/bot ./cmd/bot && go build -o ../bin/replay ./cmd/replay
go test ./... -race          # must be green
```

Dry run against a local server (see section 6) with `python3 tools/liverun.py --bots twin,economist,sniper
--ticks 50 --tick-ms 1000 --round-seconds 2`. The bot must finish first or second and print no `WARNING`.

## 1. Ask the organisers (the bot cannot read these from the API)

| Needed | Flag | If unknown |
|---|---|---|
| PLAYING ticks per round | `--ticks N` (**required**) | The bot probes the server's contract limit at the start of PLAYING and logs `TICKS_MISMATCH` if `--ticks` disagrees. It then trusts the server's limit, but a wrong guess still hurts the first plan, so ask. |
| Tick interval (ms) | `--tick-ms M` | default 2000; only used for logging |
| `demandPerCustomer` | `--dpc X` | default 1.5. The organisers' generator uses 1.66. The bot also calibrates it from its own sales. |
| `demandElasticityK` | `--k X` | default 3 |
| Number of teams, number of stores, auction mode | none | If the auction mode is ZONE_PARALLEL, **stop**: only the sequential auction is supported. Tell Opus (plan Task 14). |
| Are the map and settings the same in all three rounds? | none | Do not hardcode anything; the bot rereads the map every round. |

## 2. Before each round (checklist)

- [ ] Laptop on power, sleep disabled (`caffeinate -dimsu &`), second network ready (phone hotspot).
      **This is not optional:** during testing the Mac idle-slept in the middle of games even while commands were
      running, freezing the bot for minutes.
- [ ] Server URL and **this round's team key** in hand. One bot per key: a second connection kicks the first,
      and the bot refuses to start twice on one key (lock file).
- [ ] Time to start the bot: while the server is in **LOBBY**, before the organiser starts the auction.
- [ ] Round settings from section 1 written down.

Start:

```bash
./bin/bot --server https://SERVER --api-key KEY --ticks 500 --memory memory.json \
          --params bot/params.best.json --log round1.jsonl 2>&1 | tee round1.out
```

`--params` is optional (default parameters are used without it). **Use the same `--memory memory.json` file in all
three rounds:** round 1 creates it, rounds 2 and 3 start from what round 1 learned about the other teams' bidding and the
demand settings (worth up to +17% in tests; ignored automatically if the map size or team count changes by more than 25%). `--safe` switches to the closed-form
fallbacks (static price, no rival model).

You should see within a few seconds: `starting`, then nothing until the auction opens. The first line of
`round1.jsonl` is `lobby` with the map size, team count and the parameters in force.

## 3. What to watch during a round

Open a second terminal:

```bash
tail -f round1.jsonl | grep -E '"kind":"(closed|bid_sent|TICKS_MISMATCH|ticks_confirmed|reconnected|finished)"'
```

| Log kind | Meaning | Action |
|---|---|---|
| `lobby` | Map and parameters read | Check `teams`, `stores`, `params.PlayingTicks` |
| `bid_sent` | A bid went out (`err` set = rejected) | `INSUFFICIENT_FUNDS` or a 409 on the last rounds is normal; many rejected bids in a row is not |
| `auction` | Our valuation of the round's store: `profit`, `ceiling`, `cover`, `jumps` (rounds of late-bid data), `mustWin` | If we keep losing stores to bids placed after ours, `jumps` grows and `cover` rises by itself; raise `Auction.Aggr` in the params file between rounds if it is not enough |
| `closed` | A round ended; `mine:true` is ours | **After 2 won stores the bot stops bidding. If you own none and few rounds remain it enters must-win mode by itself.** |
| `ticks_confirmed` | The server's contract limit matches `--ticks` | good |
| `TICKS_MISMATCH` (also printed as `WARNING`) | `--ticks` disagrees with the server | Stop after the round, correct the flag |
| `action` with `status` ≠ 200 | A rejected order (`code`, `msg` say why) | A few at the start are normal. A stream of `Insufficient balance` means cash ran out |
| `action` with `unknown:true` | A write got no response; the bot tracks it as pending and will not reorder | none |
| `reconnected` | The event stream dropped and was re-established | none; if it repeats every few seconds, change network |
| `price` | Per store and tick: price, stock, expected sales, unit cost, `dpc`, `k`, `calibrated` | `stock:0` for several ticks in a row means supply is stuck |
| `tick` | Our score, cash and revenue each tick | revenue should start at tick 2 |
| `plan` | Decision time (`ms`) and measured time between ticks (`gapMs`) | `ms` should stay far below `gapMs`; ticks arriving faster than we act are skipped to the newest |
| `memory` | `applied:true` = this round starts from the last round's learning | `applied:false` means the game differs in size: normal |
| `finished` | Final rank, score | save the logs |

Useful checks on the live log:

```bash
grep '"kind":"action"' round1.jsonl | grep -v '"status":200' | tail     # rejected orders
grep -c '"kind":"reconnected"' round1.jsonl                              # stream drops
```

If the process dies mid-round: **restart it immediately with the same command**. It resynchronises from the
server state; contracts and stores already owned are picked up from the stream snapshot. It cannot bid on
rounds that already closed.

## 4. Between rounds (the only allowed changes)

1. Save `round1.jsonl`, `round1.out` and the organiser's results.
2. Read the `finished` row and the `closed` rows: what did the stores cost, what did the field pay?
3. Allowed changes, nothing else:
   - swap the parameter file: `--params bot/params.best.json` / a different one / none;
   - toggle `--safe`;
   - correct `--ticks`, `--dpc`, `--k`.
4. **Do not edit code between rounds.** Feature freeze is final.
5. Start the bot again for the next lobby.

## 5. Things that go wrong, and what they look like

| Symptom | Cause | Fix |
|---|---|---|
| `another bot already runs on this API key` | a previous bot is still running | `pkill -f bin/bot`, restart |
| `--api-key and --ticks are required` | missing flag | add it |
| `GET /game/state: ...` at start | wrong URL or key, server not up | check URL and key |
| No bids at all | the bot joined after the auction started and the open round has passed | start the bot in LOBBY next time |
| Revenue stays 0 after tick 3 | no stock: check `price` rows (`stock`), `action` rejections | read the `msg` of the rejections |
| Cash ~0 after the auction | only when must-win mode bid its hard cap (we owned nothing late in the auction and were contested) | expected insurance against ending without a store; nothing to change |
| `STALL` in the log, goroutine stacks on stderr | the bot's main loop stopped for 10 s | keep the stderr (`round1.out`) for Opus; restart the bot if it does not recover. If the laptop slept, every process froze: use `caffeinate` |
| `rejoined` in the log | the bot was restarted during PLAYING | normal: it acts from the next tick, with the contracts it already had |

## 6. Local server for rehearsals

```bash
export JAVA_HOME=/opt/homebrew/opt/openjdk@25 PATH=/opt/homebrew/opt/openjdk@25/bin:$PATH
cd game-server && mvn spring-boot:run "-Dspring-boot.run.profiles=local"      # http://localhost:8080, admin secret changeme-local
python3 tools/liverun.py --bots twin,economist,sniper,maniac --ticks 50 --tick-ms 1000 --round-seconds 2
python3 tools/soak.py --games 5          # fault injection: timeouts and stream drops
python3 tools/liverun.py --bots twin,economist,sniper --ticks 500 --extra "--chaos-latency 150 --chaos-jitter 50"   # slow network
python3 tools/crosscheck.py --games 1    # twin vs the real server, tick by tick
```

The server rewrites `game-server/logs/game-server.log`; never commit it (`git checkout game-server/logs/game-server.log`).

## 7. After the event

`python3 tools/charts.py --csv results.csv --out charts` for the pitch charts (needs a tournament CSV from
`bot/cmd/tourney`). The simulator tools are in `bot/cmd/{tourney,tune,replay}`; the usage is in each file's header.
