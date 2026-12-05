# Round-3 results (plan: docs/superpowers/plans/2026-12-05-spicerush-bot-round3.md)

## Task 1 — loss and statistics gate

- `bot/eval`: loss = growth (−mean log(W/W_default)) + 1.0 × hinge (mean max(0, 1 − clip(W/W_best_rival, 0.5, 2)))
  + 0.5 × CVaR of the worst 10%; any game without a store disqualifies. Paired bootstrap p-values,
  Benjamini–Hochberg at FDR 0.10, power analysis, adoption gate (`eval.Decide`). `tourney --compare` prints both losses
  and `VERDICT: adopt|reject`. Sanity: identical parameters → `reject (no effect)`.
- Power analysis (64 paired games, competition map, 500 ticks, DurCap 50 vs 40): SD of paired relative difference
  **2.85%** → games per cell for 80% power at α = 0.05: **1% effect 64, 2% effect 16, 5% effect 3**.
  Rule for this round: at least 16 paired games per cell; 64 when the expected effect is about 1%.
