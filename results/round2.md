# Round-2 results (plan: docs/superpowers/plans/2026-12-05-spicerush-bot-improvements.md)

## Task 1 — 500-tick baseline (seed 2000, 16 games per cell, 9 maps)

| Field | Wins | No store |
|---|---|---|
| mixed | 129 / 144 | 0 |
| smart | 128 / 144 | 0 |
| self | 40 / 144 | 5 (famine, structural) |

Weak cells: famine mixed 5/16, famine smart 2/16 (the bot pays the hard cap to secure a store), spread smart 14/16.

## Task 3 — fast ticks

- Decision time (60-store map, 20 teams, 500 ticks): p50 0.07 ms, p99 0.9 ms, worst 1.5 ms. Far inside a 20–30 ms tick,
  so the planned "fast mode" (fewer price re-optimisations) is **not needed** and was not built.
- Built instead: queued events are handled as a batch and only the newest complete tick is planned; the wait for a
  tick's events is half a tick (15–250 ms); drill usage is refreshed in the background (no blocking request in the loop);
  a `plan` log row records decision time and the measured tick gap.
- Real server, 500 ticks × 500 ms (the fastest the server allows), twin vs economist, sniper, maniac:
  **1st, 6,522,545** vs 3,445,341; 500 plans, decision p99 0.79 ms; 0 rejected requests, 0 stalls, 0 duplicate contracts.
