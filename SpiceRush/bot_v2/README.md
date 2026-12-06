# SpiceRush bot (v2.1: v2 strategy + connection fixes)

v2.1 changes (connection only; auction, pricing and supply are v2's): re-reads the map when the auction starts or a round names an unknown store; applies a closed round's result at once; ignores stale balance polls; corrects cash from INSUFFICIENT_FUNDS replies.

Copy this `bot/` folder into the root of the SpiceRush repo (next to `game-server/` and `playbot/`).
Needs Go 1.22+. Standard library only.

```bash
cd bot
go build -o spicerush-bot ./cmd/bot
./spicerush-bot --server http://SERVER:8080 --api-key YOUR_KEY --ticks 500 --memory memory.json --log round.jsonl
```

- Start it while the server is in LOBBY. `--ticks` (PLAYING ticks per round) is required: 500.
- `--memory memory.json`: use the same file in all rounds; round 1 creates it, later rounds start from what was learned.
- Optional: `--params params.best.json`, `--dpc` / `--k` (announced demand settings; the bot also learns them),
  `--safe` (simple fallback logic). The bot exits by itself when the game finishes; Ctrl+C stops it early.
- Keep the machine awake during a round (macOS: `caffeinate -i`).
