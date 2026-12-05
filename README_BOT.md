# SpiceRush winner bot: install and run

Unzip this archive at the **root of the base SpiceRush repo** (the folder that has `game-server/`, `playbot/`,
`README.md`). It only adds files; it changes nothing that came with the base repo.

## What is in the archive

| Path | What it is |
|---|---|
| `bot/` | The bot (Go module `spicerush`, standard library only): exact server maths (`twin`), decisions (`agent/...`), live client (`live`), simulator (`sim`), tournaments (`arena`, `cmd/tourney`, `cmd/tune`, `cmd/replay`) |
| `bot/params.best.json` | The tested parameter set (same as the built-in defaults) |
| `tools/` | Python helpers: `liverun.py` (play a real game with several bots), `crosscheck.py` (simulator vs server), `soak.py` (fault-injection test), `mapgen.py` (test maps), `experiments.py`, `charts.py`, `verify_facts.py`, `make_strategy_pdf.py`, API fixtures |
| `maps/` | Generated test maps: `.zip` for the server (`POST /admin/map/upload`), `.json` for the simulator |
| `results/` | A/B experiment results |
| `docs/RUNBOOK.md` | Competition-day instructions |
| `docs/SpiceRush_Bot_Strategy.pdf` | The strategy in diagrams |
| `docs/superpowers/plans/...` | The full implementation plan |
| `SONNET_HANDOFF.md` | Code map, test results, review findings |

## Requirements

- Go 1.22 or newer (`go version`)
- For a local server: JDK 25 and Maven 3.9 (see the base `README.md`)
- Python 3 for `tools/` (standard library; `charts.py` also needs matplotlib)

## Check that it works on a new machine

```bash
cd bot
go build ./... && go test ./...          # all packages must print ok
```

## Play

Start the bot while the server is in LOBBY. `--ticks` is required: the organisers said **500**.

```bash
cd bot && go build -o ../bin/bot ./cmd/bot && cd ..
./bin/bot --server https://SERVER --api-key YOUR_KEY --ticks 500 --memory memory.json --log round1.jsonl 2>&1 | tee round1.out
```

Optional: `--dpc 1.66` / `--k 3` if the organisers announce demand settings (the bot also learns them),
`--params bot/params.best.json`, `--safe` (simple fallback logic). Watch and troubleshoot with `docs/RUNBOOK.md`.

## Test locally against the base server

```bash
cd game-server && mvn spring-boot:run "-Dspring-boot.run.profiles=local"     # other terminal; http://localhost:8080
python3 tools/liverun.py --bots twin,economist,sniper,maniac --ticks 500 --tick-ms 500 --round-seconds 2
python3 tools/crosscheck.py --games 1 --ticks 500                            # simulator must match the server
python3 tools/soak.py --games 5 --ticks 500                                  # timeouts and dropped streams injected
```

Simulator tournaments (no server needed):

```bash
cd bot && go run ./cmd/tourney --maps ../maps --fields mixed,smart,self --games 12 --ticks 500 --out results.csv
```

Keep the laptop awake during any long run (`caffeinate -i` on macOS): a sleeping machine freezes the bot and the server.
