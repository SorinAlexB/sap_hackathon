#!/usr/bin/env python3
"""Run one full game on a local server with several bots and print the standings.

  python3 tools/liverun.py --bots twin,playbot,naive --ticks 50 --tick-ms 2000 --round-seconds 2

Bots: twin | naive | economist (Go bot, bot/cmd/bot) and playbot (the reference bot in playbot/).
The server must already run with the local profile. Standard library only.
Logs and the final results are written to --out (default: a new temp dir).
"""
import argparse, json, os, subprocess, sys, tempfile, time, urllib.error, urllib.request

KEYS = ["alpha-key-0000000100000000000000", "beta-key-00000000200000000000000", "gamma-key-0000000300000000000000",
        "delta-key-0000000400000000000000", "epsilon-key-00000050000000000000", "zeta-key-00000006000000000000000",
        "eta-key-000000007000000000000000", "theta-key-0000000800000000000000"]
SPECTATOR = "spectator00000000000000000000000"
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def call(base, method, path, admin=None, key=None, body=None):
    h = {"Content-Type": "application/json"}
    if admin: h["X-Admin-Secret"] = admin
    if key: h["X-Api-Key"] = key
    req = urllib.request.Request(base + path, method=method, headers=h, data=json.dumps(body).encode() if body is not None else None)
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            raw = r.read().decode()
            return r.status, json.loads(raw) if raw.strip() else None
    except urllib.error.HTTPError as e:
        raw = e.read().decode()
        try: return e.code, json.loads(raw)
        except ValueError: return e.code, raw


def build(out):
    env = dict(os.environ)
    paths = {}
    for name, d, pkg in (("bot", "bot", "./cmd/bot"), ("playbot", "playbot", "./cmd/bot")):
        exe = os.path.join(out, name)
        r = subprocess.run(["go", "build", "-o", exe, pkg], cwd=os.path.join(ROOT, d), capture_output=True, text=True, env=env)
        if r.returncode: sys.exit(f"build {name} failed:\n{r.stderr}")
        paths[name] = exe
    return paths


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--server", default="http://localhost:8080")
    ap.add_argument("--admin-secret", default="changeme-local")
    ap.add_argument("--bots", default="twin,playbot")
    ap.add_argument("--ticks", type=int, default=50)
    ap.add_argument("--tick-ms", type=int, default=2000)
    ap.add_argument("--round-seconds", type=int, default=2)
    ap.add_argument("--balance", type=int, default=100000)
    ap.add_argument("--teams", type=int, default=0, help="number of teams (default: one per bot); above 8, teams 'R2 Team NN' are created")
    ap.add_argument("--map", default="", help="map name from maps/ (uploaded once per run); default: the server's Default map")
    ap.add_argument("--true-dpc", type=float, default=0, help="server demandPerCustomer (0 = server default 1.5); bots are not told")
    ap.add_argument("--extra", default="", help="extra flags for the twin bot, e.g. '--safe'")
    ap.add_argument("--out", default="")
    a = ap.parse_args()
    out = a.out or tempfile.mkdtemp(prefix="liverun-")
    os.makedirs(out, exist_ok=True)
    bots = a.bots.split(",")
    exes = build(out)
    base, adm = a.server, a.admin_secret

    for g0 in call(base, "GET", "/admin/games", admin=adm)[1] or []:
        gid0 = g0.get("gameId") or g0.get("id")
        if g0.get("status") in ("CREATED", "AUCTION", "PLAYING"):
            call(base, "POST", f"/admin/game/{gid0}/cancel", admin=adm)
        elif g0.get("status") == "DRAFT":
            call(base, "DELETE", f"/admin/game/{gid0}", admin=adm)
    call(base, "POST", "/admin/reset", admin=adm)
    teams = call(base, "GET", "/admin/teams", admin=adm)[1]
    by_key = {t["name"]: t["id"] for t in teams}
    names = ["Team Alpha", "Team Beta", "Team Gamma", "Team Delta", "Team Epsilon", "Team Zeta", "Team Eta", "Team Theta"]
    n = a.teams or len(bots)
    pad = ["economist", "sniper", "tierurgency", "supplyhog", "latesniper", "maniac"]
    bots = bots + [pad[i % len(pad)] for i in range(n - len(bots))]
    keys = KEYS
    if n > len(KEYS):
        # create (or re-key) teams 'R2 Team NN': keys are only returned at creation or reset
        names = [f"R2 Team {i+1:02d}" for i in range(n)]
        existing = {t["name"]: t["id"] for t in teams}
        new = [x for x in names if x not in existing]
        creds = {}
        if new:
            st, made = call(base, "POST", "/admin/teams/named-bulk", admin=adm, body={"names": new})
            assert st == 201, (st, made)
            creds.update({c["name"]: c["apiKey"] for c in made})
        for x in names:
            if x not in creds:
                st, c = call(base, "POST", f"/admin/teams/{existing[x]}/reset-key", admin=adm)
                assert st == 200, (st, c)
                creds[x] = c["apiKey"]
        keys = [creds[x] for x in names]
        teams = call(base, "GET", "/admin/teams", admin=adm)[1]
        by_key = {t["name"]: t["id"] for t in teams}
        json.dump(dict(zip(names, keys)), open(os.path.join(out, "keys.json"), "w"), indent=1)
    seats = list(zip(bots, keys, names))[:n]
    ids = [by_key[x] for _, _, x in seats]
    map_id = None
    if a.map:
        zp = os.path.join(ROOT, "maps", a.map + ".zip")
        r = subprocess.run(["curl", "-s", "-X", "POST", base + "/admin/map/upload", "-H", "X-Admin-Secret: " + adm,
                            "-F", "file=@" + zp], capture_output=True, text=True)
        up = json.loads(r.stdout)
        if "mapId" in up:
            map_id = up["mapId"]
        else:  # already uploaded in an earlier run: reuse it
            maps = call(base, "GET", "/admin/maps", admin=adm)[1]
            map_id = next(m.get("id") or m.get("mapId") for m in maps if m.get("name") == a.map)
    st, g = call(base, "POST", "/admin/game/init", admin=adm, body={
        "name": f"liverun-{int(time.time())}", "tickIntervalMs": a.tick_ms, "playingTicks": a.ticks,
        "auctionRoundDurationSeconds": a.round_seconds, "startingBalance": a.balance, "participatingTeamIds": ids, "mapId": map_id,
        **({"demandPerCustomer": a.true_dpc} if a.true_dpc else {})})
    assert st == 200, (st, g)
    gid = g["gameId"]
    assert call(base, "POST", f"/admin/game/{gid}/publish", admin=adm)[0] == 200

    procs = []
    for i, (kind, key, name) in enumerate(seats):
        log = open(os.path.join(out, f"{i}-{kind}.log"), "w")
        if kind == "playbot":
            cmd = [exes["playbot"], "--server", base, "--api-key", key, "--contract-dur", str(max(1, a.ticks // 10))]
        else:
            cmd = [exes["bot"], "--server", base, "--api-key", key, "--agent", kind, "--ticks", str(a.ticks),
                   "--tick-ms", str(a.tick_ms), "--log", os.path.join(out, f"{i}-{kind}.jsonl")]
            if kind == "twin" and a.extra: cmd += a.extra.split()
        procs.append((kind, name, subprocess.Popen(cmd, stdout=log, stderr=subprocess.STDOUT)))
    # wait until every bot is identified and connected
    for _ in range(100):
        lobby = call(base, "GET", "/admin/lobby", admin=adm)[1]["teams"]
        ready = [t for t in lobby if t["name"] in [x[2] for x in seats] and t["active"] and t["connected"]]
        if len(ready) == len(seats): break
        time.sleep(0.2)
    else:
        sys.exit("bots did not connect; see logs in " + out)
    t0 = time.time()
    assert call(base, "POST", f"/admin/game/{gid}/start-auction", admin=adm)[0] == 200
    last = None
    # generous: a paused server (laptop sleep, GC) must not look like a bot failure
    while time.time() - t0 < 900 + a.ticks * a.tick_ms / 1000 * 2:
        s = call(base, "GET", f"/admin/game/{gid}/status", admin=adm)[1]
        phase = s.get("phase") or s.get("status")
        if phase != last: print(f"[{time.time()-t0:5.1f}s] {phase}", flush=True); last = phase
        if phase in ("FINISHED", "CANCELLED"): break
        time.sleep(0.5)
    time.sleep(1)
    lb = call(base, "GET", "/leaderboard", key=SPECTATOR)[1]
    res = call(base, "GET", f"/admin/game/{gid}/results", admin=adm)[1]
    json.dump(res, open(os.path.join(out, "results.json"), "w"), indent=1)
    kinds = {n: k for k, _, n in seats}
    print("\nFinal standings:")
    for i, e in enumerate(lb):
        print(f"  {i+1}. {e['teamName']:14s} {kinds.get(e['teamName'], '?'):9s} score {e['score']:>9d} cash {e['balance']:>9d} revenue {e['totalRevenue']:>9d} {e.get('classificationStatus') or ''}")
    codes = {}
    for i, (kind, name, p) in enumerate(procs):
        try: codes[f"{i}-{kind}"] = p.wait(timeout=15)
        except subprocess.TimeoutExpired:
            p.terminate(); codes[f"{i}-{kind}"] = "timeout"
    json.dump(codes, open(os.path.join(out, "exit_codes.json"), "w"))
    print("logs:", out)


if __name__ == "__main__":
    main()
