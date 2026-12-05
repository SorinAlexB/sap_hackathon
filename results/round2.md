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

## Task 1 — tuning at 500 ticks

Experiments (`results/exp500/experiments.md`, paired A/B, 6 cells each): every single-parameter change moves net worth by
about ±1% at 500 ticks (DurCap 50: +1.0%, buffer 0.5: +1.3%, price period 1: +1.1%); none is significantly better in half
the cells, so none passes the adoption rule. Tuner (64 configurations, 6 maps, 500 ticks): the current defaults win the
final 64-game round; the best alternative is −0.8%. **Defaults kept.**

## Task 2 — late snipers

- New opponent `latesniper`: commits to its own price in the last 60–160 ms with the lowest latency, so its bid lands
  after ours and cannot be answered. New tournament field `snipers`.
- Found: against 7 late snipers on the famine map the bot ended **without a store in 50 of 50 games**. Two causes:
  (1) must-win mode led early, and a leader cannot raise, so a sniper only had to beat the visible bid by 1;
  (2) the must-win hard cap kept a working-capital reserve of ~86k out of 100k. Fixed: once a late bid has been seen,
  must-win makes a single shot at the last safe moment with the hard cap; without a store the reserve is capped at 25%
  of cash. Now **0 of 50** (test `TestNoStoreAgainstLateSnipers`).
- 500-tick fields after the fix (seed 2000, 144 games each): snipers 138 wins; mixed 129 → 132; smart 128 → 137;
  no store in mixed/smart/snipers: 0. Famine self-play: 32/128 seats without a store before and after (structural minimum).
- Defence parameters (A/B on snipers/mixed/smart, 4 maps): `Aggr` 4 +6.2% vs snipers, exactly 0 elsewhere → **adopted**.
  `ShotLeadMs` 800: +5.7% snipers, +3.3% mixed, but bigzone smart −5.6% → rejected. `CoverQ` ≈ 0, `PriorCover` slightly
  negative → rejected.
