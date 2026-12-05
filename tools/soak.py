#!/usr/bin/env python3
"""Soak test: many real games with injected faults.

  python3 tools/soak.py --games 20 --chaos-timeout 0.05 --chaos-kill 20s

Each game runs the twin bot (with request timeouts injected before and after the server answered, and the
SSE stream dropped every ~20 s) against three opponents. Pass = in every game the twin bot exits 0, finishes
the game, owns at least one store and never ordered the same contract twice. Prints one line per game and
a verdict; exit code 1 on any failure.
"""
import argparse, shutil, collections, json, os, subprocess, sys, tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def analyse(out):
    rows = [json.loads(l) for l in open(os.path.join(out, "0-twin.jsonl"))]
    codes = json.load(open(os.path.join(out, "exit_codes.json")))
    fin = [r for r in rows if r["kind"] == "finished"]
    mine = [r for r in rows if r["kind"] == "closed" and r.get("mine")]
    seen = collections.defaultdict(set)
    for r in rows:
        if r["kind"] == "state":
            for c in r.get("contracts") or []:
                seen[(c["store"], c["sup"], c["qty"], c["offer"], c["dur"], c["end"])].add(c["id"])
    dups = sum(1 for ids in seen.values() if len(ids) > 1)
    acts = [r for r in rows if r["kind"] == "action"]
    return {
        "exit": codes.get("0-twin"), "finished": bool(fin), "rank": fin[0]["rank"] if fin else None,
        "stores": len(mine), "dups": dups, "unknown": sum(1 for a in acts if a.get("unknown")),
        "reconnects": sum(1 for r in rows if r["kind"] == "reconnected"),
        "contracts": len(seen),
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--games", type=int, default=20)
    ap.add_argument("--chaos-timeout", default="0.05")
    ap.add_argument("--chaos-kill", default="20s")
    ap.add_argument("--ticks", type=int, default=30)
    ap.add_argument("--tick-ms", type=int, default=500)
    ap.add_argument("--round-seconds", type=int, default=1)
    ap.add_argument("--bots", default="twin,economist,sniper,maniac")
    ap.add_argument("--server", default="http://localhost:8080")
    a = ap.parse_args()
    base = tempfile.mkdtemp(prefix="soak-")
    bad = 0
    for g in range(a.games):
        out = os.path.join(base, f"game{g}")
        # keep the Mac awake: an idle sleep freezes the server and every bot (a false failure)
        awake = ["caffeinate", "-i"] if shutil.which("caffeinate") else []
        r = subprocess.run(awake + [sys.executable, os.path.join(ROOT, "tools", "liverun.py"), "--server", a.server, "--bots", a.bots,
                            "--ticks", str(a.ticks), "--tick-ms", str(a.tick_ms), "--round-seconds", str(a.round_seconds),
                            "--extra", f"--chaos-timeout {a.chaos_timeout} --chaos-kill {a.chaos_kill}", "--out", out],
                           capture_output=True, text=True)
        try:
            s = analyse(out)
        except Exception as e:
            print(f"game {g}: ANALYSIS FAILED {e}\n{r.stdout[-300:]}{r.stderr[-300:]}", flush=True); bad += 1; continue
        ok = s["exit"] == 0 and s["finished"] and s["stores"] >= 1 and s["dups"] == 0
        bad += not ok
        print(f"game {g}: {'OK  ' if ok else 'FAIL'} {s}", flush=True)
    print(f"\nSOAK {'PASS' if bad == 0 else 'FAIL'}: {a.games - bad}/{a.games} games clean. logs: {base}")
    sys.exit(1 if bad else 0)


if __name__ == "__main__":
    main()
