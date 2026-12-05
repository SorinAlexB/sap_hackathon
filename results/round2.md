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

## Task 4 — live, 20 teams, 60-store competition map, 500 ticks × 500 ms

Twin **2nd with 4,340,684**, 2.8% behind a `sniper` opponent (4,464,473), ahead of 18 others; stores bought for 61,406 and
10,153 (1.6% of final worth). 500 plans, decision p99 1.45 ms, 0 stalls, 0 rejected requests. The gap is revenue
(9.12M vs 8.67M), i.e. store/zone quality in that seed; in simulation the bot wins 14/16 such games. One game, so noise is
large; kept as a watch item. `tools/liverun.py` gained `--teams N` (creates or re-keys `R2 Team NN`) and `--map NAME`.

## Task 5 — contested cheap drill

`Supply.GapOverbid`: on a contested drill at least 20% cheaper than the next drill with room, offer that share of the
price gap (never the whole gap). A/B (16 games, 500 ticks): 0.15: spread +16%/+11%; **0.2: spread +17.2% mixed, +14.4%
smart**; 0.3: +14%; 0.5: +8%; 0.8: −1 to −4%. Other maps: no change (the rule needs a 20% gap). **Adopted 0.2.**

## Task 6 — learning between rounds

`--memory FILE`: round N saves late-bid jumps, the clearing-price ratio, calibrated demand and prices paid; round N+1
starts from them if the game has the same size within 25%. Paired test (round 2 with vs without round 1's memory, 16
pairs, 4 maps × 3 fields): better or equal in all 12 cells, significantly better in 2 (default smart +10.8%, spread smart
+17.0%), never worse, no store lost. **Kept; recommended for rounds 2 and 3.**

## Task 7 — store shortage

`Auction.MustWinEase`: the must-win bid is the hard cap scaled by `1 − ease × (1 − danger)`, danger = how far storeless
teams outnumber the stores left (full hard cap on the last store). A/B (24 games, 500 ticks): 0.8: famine **+46.7% mixed,
+36.1% smart, +3.0% snipers**; competition and default unchanged; no store ever lost. Famine self-play: 48/192 seats
without a store at ease 0, 0.5 and 0.8 (structural minimum). **Adopted 0.8.**

## Task 8 — final gate

- Regression (fresh seeds 7000, 12 games per cell, 9 maps): wins at 50 / 500 / 1800 ticks —
  mixed 107 / 102 / 98, smart 108 / 105 / 104, snipers 92 / 101 / 100 (of 108 each); **0 games without a store** in
  mixed, smart and snipers. At 500 ticks: mixed 94% (baseline 90%), smart 97% (baseline 89%).
  Weak cells: duel vs late sniper at 50 ticks (3/12), famine vs snipers (6/12).
- Live cross-check at 500 ticks, 8 teams incl. a late sniper: identical on all 499 ticks.
- Soak at 500 ticks with injected timeouts and 13–15 stream drops per game: **5/5 clean**, 1st in 4, 2nd in 1.
- Bot-only zip rebuilt (`dist/spicerush-bot.zip`, 60 KB); builds on the original base repo.
- New document: `docs/SpiceRush_Bot_Logic_and_Math.pdf` (logic, strategy, maths and statistics).
