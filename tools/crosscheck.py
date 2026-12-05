#!/usr/bin/env python3
"""Check that the Go twin reproduces the real server tick by tick.

  python3 tools/crosscheck.py --games 3 --bots twin,economist,sniper,maniac,dumper,ratingbuilder

Plays real games on the local server with Go bots only (rival actions must be logged), then replays each
game's logs through bot/cmd/replay. Pass = every tick: team cash, store ratings, stock and final scores
identical. Prints the first differing tick and field otherwise and exits 1.
"""
import argparse, shutil, os, subprocess, sys, tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--games", type=int, default=3)
    ap.add_argument("--bots", default="twin,economist,sniper,maniac,dumper,ratingbuilder")
    ap.add_argument("--ticks", type=int, default=50)
    ap.add_argument("--tick-ms", type=int, default=500)
    ap.add_argument("--round-seconds", type=int, default=2)
    ap.add_argument("--server", default="http://localhost:8080")
    a = ap.parse_args()
    if "playbot" in a.bots:
        sys.exit("playbot writes no action log; use Go bots only")
    base = tempfile.mkdtemp(prefix="crosscheck-")
    ok = True
    for g in range(a.games):
        out = os.path.join(base, f"game{g}")
        # keep the Mac awake: an idle sleep freezes the server and every bot (a false failure)
        awake = ["caffeinate", "-i"] if shutil.which("caffeinate") else []
        r = subprocess.run(awake + [sys.executable, os.path.join(ROOT, "tools", "liverun.py"), "--server", a.server, "--bots", a.bots,
                            "--ticks", str(a.ticks), "--tick-ms", str(a.tick_ms), "--round-seconds", str(a.round_seconds), "--out", out],
                           capture_output=True, text=True)
        if r.returncode:
            print(r.stdout[-800:], r.stderr[-800:]); sys.exit("game failed")
        rp = subprocess.run(["go", "run", "./cmd/replay", "--logs", out], cwd=os.path.join(ROOT, "bot"), capture_output=True, text=True)
        print(f"game {g}: {rp.stdout.strip() or rp.stderr.strip()}   (logs {out})")
        ok = ok and rp.returncode == 0
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
