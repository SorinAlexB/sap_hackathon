#!/usr/bin/env python3
"""Run the plan's Task 13 experiments with the simulator and collect the evidence in results/.

  python3 tools/experiments.py --games 20 --out results

Each experiment is a paired A/B (same seeds, same seats, only the candidate's parameters differ) run by
bot/cmd/tourney --compare on the maps competition, drought and famine at 50, 300 and 1800 ticks, against the
mixed and smart fields. For every experiment the script writes the CSV and appends the summary lines to
results/experiments.md. Opus reads results/experiments.md and decides; this script decides nothing.
Needs: python3 tools/mapgen.py --all --out maps  (run once)
"""
import argparse, json, os, subprocess, sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BOT = os.path.join(ROOT, "bot")


def default_params():
    out = subprocess.run(["go", "run", "./cmd/tourney", "--print-defaults"], cwd=BOT, capture_output=True, text=True)
    return json.loads(out.stdout)


def tweak(base, path, value):
    p = json.loads(json.dumps(base))
    d = p
    for k in path[:-1]:
        d = d[k]
    d[path[-1]] = value
    return p


EXPERIMENTS = [  # (id, title, path in Params, alternative values)
    ("E1", "cancel one tick before expiry (A = on, B = off)", ["Supply", "CancelEarly"], [False]),
    ("E2", "price: rival/rating weight (A = 1.0)", ["Pricing", "RivalWeight"], [0.0, 0.5]),
    ("E4", "late-jump cover multiplier Aggr (A = 1.25)", ["Auction", "Aggr"], [0.6, 2.0, 4.0]),
    ("E4b", "cover before 3 rounds of data, share of ceiling (A = 0.05)", ["Auction", "PriorCover"], [0.0, 0.2, 0.5]),
    ("E4c", "quantile of late jumps used as cover (A = 0.8)", ["Auction", "CoverQ"], [0.5, 1.0]),
    ("E5", "overbid on contested drills (A = 0.5)", ["Supply", "Overbid"], [0.0, 1.0]),
    ("E6", "shelf buffer in ticks of sales (A = 1.0)", ["Supply", "BufferTicks"], [0.0, 0.5, 2.0]),
    ("E6b", "longest contract signed (A = 12)", ["Supply", "DurCap"], [5, 8, 20, 40]),
    ("E7", "reserve for working capital in the auction, ticks (A = 8)", ["Auction", "ReserveTicks"], [3, 15, 25]),
]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--games", type=int, default=20)
    ap.add_argument("--out", default="results")
    ap.add_argument("--maps", default=os.path.join(ROOT, "maps"))
    ap.add_argument("--ticks", default="50,300,1800")
    a = ap.parse_args()
    a.out, a.maps = os.path.abspath(a.out), os.path.abspath(a.maps)  # tourney runs from bot/
    os.makedirs(a.out, exist_ok=True)
    base = default_params()
    md = open(os.path.join(a.out, "experiments.md"), "w")
    md.write("# Simulator experiments (paired A/B, positive = B better than A)\n\n"
             f"maps competition, drought, famine; ticks {a.ticks}; {a.games} games per cell; "
             "'B vs A' is the mean relative net-worth change of the candidate with its 95% bootstrap interval.\n\n")
    for eid, title, path, values in EXPERIMENTS:
        for v in values:
            alt = os.path.join(a.out, f"alt-{eid}-{v}.json")
            json.dump(tweak(base, path, v), open(alt, "w"), indent=1)
            csv = os.path.join(a.out, f"{eid}-{v}.csv")
            r = subprocess.run(["go", "run", "./cmd/tourney", "--maps", a.maps, "--only", "competition,drought,famine",
                                "--fields", "mixed,smart", "--games", str(a.games), "--ticks", a.ticks, "--compare", alt, "--out", csv],
                               cwd=BOT, capture_output=True, text=True)
            if r.returncode:
                sys.exit(f"tourney failed for {eid} B={v}:\n{r.stderr[-1500:]}")
            md.write(f"## {eid}: {title}, B = {v}\n\n```\n{r.stdout.strip()}\n```\n\n")
            md.flush()
            print(f"{eid} B={v}: done", flush=True)
    md.close()
    print("summary in", os.path.join(a.out, "experiments.md"))


if __name__ == "__main__":
    main()
