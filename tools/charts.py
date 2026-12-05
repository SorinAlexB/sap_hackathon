#!/usr/bin/env python3
"""Pitch charts from tournament CSVs (bot/cmd/tourney).

  python3 tools/charts.py --csv results.csv [--trace trace.csv] --out charts

Writes PNGs: net_worth_by_map.png (candidate vs best rival), spend_and_rank.png (auction spend and rank by
agent type), trajectories.png (price and rating of the candidate's stores in one game; needs --trace).
Needs matplotlib. The 'auction price paid / forecast profit by round' chart of the plan needs the bot's
valuation log (the JSONL from cmd/bot) and is not produced here.
"""
import argparse, collections, csv, os
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--csv", required=True)
    ap.add_argument("--trace", default="")
    ap.add_argument("--out", default="charts")
    a = ap.parse_args()
    os.makedirs(a.out, exist_ok=True)
    rows = [r for r in csv.DictReader(open(a.csv)) if r.get("variant", "A") == "A"]
    games = collections.defaultdict(list)
    for r in rows:
        games[(r["map"], r["field"], r["ticks"], r["dpc"], r["seed"])].append(r)

    # 1. candidate net worth relative to the best rival, per (map, field, ticks)
    ratio = collections.defaultdict(list)
    for (m, f, t, d, s), rs in games.items():
        cand = [r for r in rs if r["agent"] == "cand"]
        if not cand:
            continue
        best = max(int(r["net_worth"]) for r in rs if r["agent"] != "cand")
        ratio[(m, f, t)].append(int(cand[0]["net_worth"]) / best if best > 0 else 1)
    keys = sorted(ratio)
    fig, ax = plt.subplots(figsize=(max(8, len(keys) * 0.6), 5))
    ax.bar(range(len(keys)), [sum(ratio[k]) / len(ratio[k]) for k in keys], color="#2f5d3f")
    ax.axhline(1, color="black", lw=0.8)
    ax.set_xticks(range(len(keys)))
    ax.set_xticklabels([f"{m}\n{f}\nT={t}" for m, f, t in keys], fontsize=7)
    ax.set_ylabel("candidate net worth / best rival")
    ax.set_yscale("log")
    ax.set_title("Candidate vs best rival (above 1 = winning)")
    fig.tight_layout(); fig.savefig(os.path.join(a.out, "net_worth_by_map.png"), dpi=150); plt.close(fig)

    # 2. auction spend and mean rank by agent type
    spend, rank = collections.defaultdict(list), collections.defaultdict(list)
    for r in rows:
        spend[r["agent"]].append(int(r["auction_spend"]))
        rank[r["agent"]].append(int(r["rank"]))
    ag = sorted(spend, key=lambda k: sum(rank[k]) / len(rank[k]))
    fig, (a1, a2) = plt.subplots(1, 2, figsize=(11, 4))
    a1.bar(ag, [sum(spend[k]) / len(spend[k]) for k in ag], color="#8a6d3b"); a1.set_title("mean auction spend"); a1.tick_params(axis="x", rotation=60)
    a2.bar(ag, [sum(rank[k]) / len(rank[k]) for k in ag], color="#2f5d3f"); a2.set_title("mean rank (1 = best)"); a2.tick_params(axis="x", rotation=60)
    fig.tight_layout(); fig.savefig(os.path.join(a.out, "spend_and_rank.png"), dpi=150); plt.close(fig)

    # 3. price and rating trajectories of the candidate's stores
    if a.trace:
        tr = [r for r in csv.DictReader(open(a.trace)) if r["agent"] == "cand"]
        by = collections.defaultdict(list)
        for r in tr:
            by[r["store"]].append(r)
        fig, (p1, p2) = plt.subplots(2, 1, figsize=(9, 6), sharex=True)
        for s, rs in by.items():
            p1.plot([int(r["tick"]) for r in rs], [int(r["price"]) for r in rs], label=f"store {s}")
            p2.plot([int(r["tick"]) for r in rs], [float(r["rating"]) for r in rs])
        p1.set_ylabel("price"); p2.set_ylabel("rating"); p2.set_xlabel("tick"); p1.legend()
        fig.suptitle("Candidate stores: price and rating"); fig.tight_layout()
        fig.savefig(os.path.join(a.out, "trajectories.png"), dpi=150); plt.close(fig)
    print("charts written to", a.out)


if __name__ == "__main__":
    main()
