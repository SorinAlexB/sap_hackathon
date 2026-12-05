#!/usr/bin/env python3
"""Verify the server mechanics the bot depends on (plan section 2) against a live local server.

Usage: python3 tools/verify_facts.py --server http://localhost:8080 --admin-secret changeme-local
Needs a freshly started local-profile server (seeded demo teams). Standard library only.
Prints one line per fact; exits 0 with "ALL FACTS HOLD" only if F1, F2, F7, F11a, F12 pass.
"""
import argparse, http.client, json, math, os, statistics, sys, threading, time, urllib.error, urllib.parse, urllib.request

KEYS = {"Team Alpha": "alpha-key-0000000100000000000000", "Team Beta": "beta-key-00000000200000000000000"}
FIX = os.path.join(os.path.dirname(os.path.abspath(__file__)), "fixtures")
RESULTS = {}


def call(base, method, path, key=None, admin=None, body=None):
    headers = {"Content-Type": "application/json"}
    if key: headers["X-Api-Key"] = key
    if admin: headers["X-Admin-Secret"] = admin
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(base + path, data=data, method=method, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            raw = r.read().decode()
            return r.status, (json.loads(raw) if raw.strip() else None)
    except urllib.error.HTTPError as e:
        raw = e.read().decode()
        try: return e.code, json.loads(raw)
        except ValueError: return e.code, raw


def save(name, obj):
    os.makedirs(FIX, exist_ok=True)
    with open(os.path.join(FIX, name + ".json"), "w") as f:
        json.dump(obj, f, indent=2, sort_keys=True)


class Team:
    """One scripted team: REST helper plus an SSE reader thread keeping the latest events."""
    def __init__(self, base, name, key, capture=False):
        self.base, self.name, self.key, self.capture = base, name, key, capture
        self.tick, self.phase, self.leaderboard = 0, None, []
        self.market, self.contracts, self.zone = {}, [], None
        self.ratings = {}            # tick -> {storeId: rating}
        self.auctions = []           # (recv_time, event) in arrival order
        self.tick_time = {}          # tick -> local receive time
        self.seen = set()
        self.stop = False
        threading.Thread(target=self._read, daemon=True).start()

    def api(self, method, path, body=None):
        return call(self.base, method, path, key=self.key, body=body)

    def _read(self):
        u = urllib.parse.urlparse(self.base)
        conn = http.client.HTTPConnection(u.hostname, u.port, timeout=60)
        conn.request("GET", "/stream", headers={"X-Api-Key": self.key, "Accept": "text/event-stream"})
        resp = conn.getresponse()
        event, data = None, []
        while not self.stop:
            line = resp.readline()
            if not line: break
            line = line.decode().rstrip("\n").rstrip("\r")
            if line.startswith("event:"): event = line[6:].strip()
            elif line.startswith("data:"): data.append(line[5:].strip())
            elif line == "" and event:
                try: self._on(event, json.loads("\n".join(data)) if data else None)
                except ValueError: pass
                event, data = None, []

    def _on(self, event, d):
        now = time.time()
        tag = event + ("_" + d.get("status", "") if event == "auction" and d else "")
        if self.capture and tag not in self.seen and (event != "contracts" or d.get("contracts")) \
                and (event != "market" or d.get("stores")):
            self.seen.add(tag); save("sse_" + tag.lower(), d)
        if event == "tick":
            self.phase, self.leaderboard = d["phase"], d["leaderboard"]
            self.tick_time.setdefault(d["tick"], now)
            self.tick = d["tick"]
        elif event == "market":
            self.market = {s["storeId"]: s for s in d["stores"]}
        elif event == "contracts":
            self.contracts = d["contracts"]
        elif event == "zone-stats":
            self.zone = d
        elif event == "auction":
            self.auctions.append((now, d))

    def wait_tick(self, n, settle=0.2, timeout=120):
        end = time.time() + timeout
        while self.tick < n and self.phase != "FINISHED":
            if time.time() > end: raise TimeoutError(f"{self.name} never saw tick {n}")
            time.sleep(0.01)
        time.sleep(settle)   # let market/contracts/zone-stats of the same broadcast arrive

    def balance(self):
        return self.api("GET", "/teams/me")[1]["balance"]

    def find(self, supplier, qty, offer):
        return [c for c in self.contracts if c["supplierId"] == supplier and c["quantityPerTick"] == qty and c["offeredPrice"] == offer]

    def stock(self, store):
        return self.market.get(store, {}).get("usedShelfSpace", 0)


def report(fact, ok, detail):
    RESULTS[fact] = ok
    print(f"{fact}: {'PASS' if ok is True else 'FAIL' if ok is False else 'MEASURED'} - {detail}", flush=True)


def new_game(base, admin, ticks, tick_ms, round_s, balance, ids):
    call(base, "POST", "/admin/reset", admin=admin)
    st, g = call(base, "POST", "/admin/game/init", admin=admin, body={
        "name": f"verify-{int(time.time()*1000)}", "tickIntervalMs": tick_ms, "playingTicks": ticks,
        "auctionRoundDurationSeconds": round_s, "startingBalance": balance, "participatingTeamIds": ids, "mapId": None})
    assert st == 200, (st, g)
    gid = g["gameId"]
    st, r = call(base, "POST", f"/admin/game/{gid}/publish", admin=admin)
    assert st == 200, (st, r)
    return gid


def rating_of(zone_stats, store_id):
    for z in zone_stats["zones"]:
        for s in z["stores"]:
            if s["storeId"] == store_id: return s["rating"]


def main_game(base, admin, ids):
    gid = new_game(base, admin, ticks=50, tick_ms=1000, round_s=1, balance=500000, ids=ids)
    A = Team(base, "Team Alpha", KEYS["Team Alpha"], capture=True)
    B = Team(base, "Team Beta", KEYS["Team Beta"])
    for t in (A, B): t.api("GET", "/teams/me")
    time.sleep(0.5)
    save("get_teams_me", A.api("GET", "/teams/me")[1])
    state = A.api("GET", "/game/state")[1]
    save("get_game_state_lobby", state)
    name2id = {s["name"]: s["id"] for s in state["stores"]}
    n_stores = len(state["stores"])
    suppliers = A.api("GET", "/suppliers")[1]
    save("get_suppliers", suppliers)
    cheapest = min(suppliers, key=lambda s: s["pricePerUnit"])
    avg = sum(s["pricePerUnit"] for s in suppliers) / len(suppliers)
    park = math.ceil(3 * avg) + 1
    others = sorted([s for s in suppliers if s["id"] != cheapest["id"]], key=lambda s: s["pricePerUnit"])
    S2 = others[0]                                   # drill used for the queue-priority tests

    st, r = call(base, "POST", f"/admin/game/{gid}/start-auction", admin=admin)
    assert st == 200, (st, r)

    # --- auction: A wins round 1, B wins round 2, A tries an unaffordable bid in round 3 ---
    seen, won, f7 = [], {}, None
    while len(seen) < n_stores or A.api("GET", "/game/state")[1]["phase"] == "AUCTION":
        for _, ev in list(A.auctions):
            if ev["status"] != "OPEN" or ev["roundId"] in seen: continue
            seen.append(ev["roundId"]); k = len(seen)
            if k == 1:
                st, r = A.api("POST", "/auction/bid", {"roundId": ev["roundId"], "amount": 10}); won["A"] = ev["storeName"]
                assert st == 200, (st, r)
            elif k == 2:
                st, r = B.api("POST", "/auction/bid", {"roundId": ev["roundId"], "amount": 10}); won["B"] = ev["storeName"]
                assert st == 200, (st, r)
            elif k == 3:
                save("get_game_state_auction", A.api("GET", "/game/state")[1])
                lb = A.api("GET", "/leaderboard")[1]; save("get_leaderboard_auction", lb)
                bals = {e["teamName"]: e["balance"] for e in lb}
                report("X2 leaderboard shows rival cash mid-auction", None, f"balances={bals} (start 500000, each paid 10)")
                bal = A.balance()
                st, r = A.api("POST", "/auction/bid", {"roundId": ev["roundId"], "amount": bal + 1})
                f7 = (st, r)
                report("F7", st == 400 and "nsufficient" in json.dumps(r), f"bid {bal+1} with balance {bal} -> HTTP {st} {r}")
        time.sleep(0.01)
    t_playing = time.time()
    closed = [t for t, ev in A.auctions if ev["status"] == "CLOSED"]
    sa, sb = name2id[won["A"]], name2id[won["B"]]
    st, r = A.api("PUT", f"/stores/{sa}/pricing", {"productCategory": "PRODUCE", "qualityTier": "STANDARD", "price": 1000})
    assert st == 200, (st, r)
    st, r = B.api("PUT", f"/stores/{sb}/pricing", {"productCategory": "PRODUCE", "qualityTier": "STANDARD", "price": 20})
    assert st == 200, (st, r)

    A.wait_tick(1)
    gap = (A.tick_time[1] - (closed[-1] if closed else t_playing)) * 1000
    save("get_game_state_playing", A.api("GET", "/game/state")[1])
    save("get_store_own", A.api("GET", f"/stores/{sa}")[1])

    # --- F12: parked price keeps rating; empty shelf at a low price loses 0.04/tick ---
    A.wait_tick(4)
    ra, rb = rating_of(A.zone, sa), rating_of(A.zone, sb)
    report("F12", abs(ra - 3.0) < 1e-12 and abs(rb - (3.0 - 0.04 * 4)) < 1e-9,
           f"after 4 ticks: price 1000 (>= R, park would be {park}) rating={ra!r}; price 20 no stock rating={rb!r} (expected 2.84)")

    # --- X1: over-long duration error text, no charge ---
    b0 = A.balance()
    st, r = A.api("POST", "/contracts", {"supplierId": cheapest["id"], "storeId": sa, "quantityPerTick": 1,
                                         "offeredPrice": cheapest["pricePerUnit"], "durationTicks": 100000})
    report("X1 duration probe", None, f"HTTP {st} body={r} charged={b0 - A.balance()}")

    # --- F1: cancel one tick before expiry ---
    A.wait_tick(5)
    s = A.tick; P = cheapest["pricePerUnit"]
    st, r = A.api("POST", "/contracts", {"supplierId": cheapest["id"], "storeId": sa, "quantityPerTick": 10, "offeredPrice": P, "durationTicks": 5})
    assert st == 200, (st, r)
    A.wait_tick(s + 1)
    c = A.find(cheapest["id"], 10, P)[0]
    save("sse_contracts_active_example", c)
    A.wait_tick(s + 4)
    inv, b1 = A.stock(sa), A.balance()
    st, r = A.api("DELETE", f"/contracts/{c['contractId']}")
    b2 = A.balance()
    expect = (2 * 10 * P) - (2 * 10 * P * 20 // 100)
    report("F1", st == 200 and b2 - b1 == expect and inv == 30 and c["status"] == "ACTIVE" and c["startTick"] == s + 1,
           f"submitted tick {s}, startTick {c['startTick']}, endTick {c['endTick']}; cancelled after tick {s+4}: refund {b2-b1} (expected {expect}), units received {inv} (expected 30)")

    # --- F11a: higher offer wins the queue ---
    A.wait_tick(12)
    cap, lp = S2["capacityPerTick"], S2["pricePerUnit"]
    A.api("POST", "/contracts", {"supplierId": S2["id"], "storeId": sa, "quantityPerTick": cap, "offeredPrice": lp, "durationTicks": 3})
    B.api("POST", "/contracts", {"supplierId": S2["id"], "storeId": sb, "quantityPerTick": cap, "offeredPrice": lp + 1, "durationTicks": 3})
    A.wait_tick(13)
    ca, cb = A.find(S2["id"], cap, lp), B.find(S2["id"], cap, lp + 1)
    sa_, sb_ = (ca[0]["status"] if ca else None), (cb[0]["status"] if cb else None)
    report("F11a", sa_ == "QUEUED" and sb_ == "ACTIVE", f"full-capacity ({cap}) on drill {S2['id']}: offer {lp} (submitted first) -> {sa_}; offer {lp+1} -> {sb_}")
    bq = A.balance()
    if ca: A.api("DELETE", f"/contracts/{ca[0]['contractId']}")
    print(f"    queued cancel refund {A.balance()-bq} of {cap*lp*3} paid", flush=True)
    if cb: B.api("DELETE", f"/contracts/{cb[0]['contractId']}")

    # --- F11b: equal offers, who activates? three trials alternating who submits first ---
    outcomes = []
    for i, t0 in enumerate((16, 20, 24)):
        A.wait_tick(t0)
        first, second = (A, B) if i % 2 == 0 else (B, A)
        for t in (first, second):
            t.api("POST", "/contracts", {"supplierId": S2["id"], "storeId": sa if t is A else sb, "quantityPerTick": cap, "offeredPrice": lp, "durationTicks": 3})
            time.sleep(0.05)
        A.wait_tick(t0 + 1)
        st1 = [c["status"] for c in first.find(S2["id"], cap, lp)]
        st2 = [c["status"] for c in second.find(S2["id"], cap, lp)]
        outcomes.append(f"first-submitted={st1} second-submitted={st2}")
        for t in (A, B):
            for c in t.find(S2["id"], cap, lp): t.api("DELETE", f"/contracts/{c['contractId']}")
    report("F11b equal offers", None, "; ".join(outcomes))

    # --- F2: contract alive on the final tick is valued by the refund formula ---
    A.wait_tick(46)
    st, r = A.api("POST", "/contracts", {"supplierId": cheapest["id"], "storeId": sa, "quantityPerTick": 10, "offeredPrice": P, "durationTicks": 5})
    assert st == 200, (st, r)
    A.wait_tick(50, settle=1.0)
    me = [e for e in A.leaderboard if e["teamName"] == "Team Alpha"][0]
    inv = A.stock(sa)
    live = [(c["status"], c["startTick"], c["endTick"]) for c in A.contracts]
    implied = me["score"] - me["balance"] - inv * P
    report("F2", A.phase == "FINISHED" and implied == expect,
           f"final tick {A.tick} phase {A.phase}: score {me['score']} = balance {me['balance']} + stock {inv}x{P} + contracts {implied} (expected {expect}); live contracts {live}")
    save("get_leaderboard_final", A.api("GET", "/leaderboard")[1])
    for t in (A, B): t.stop = True
    return gap


def timing_game(base, admin, ids):
    gid = new_game(base, admin, ticks=20, tick_ms=1000, round_s=1, balance=100000, ids=ids)
    A = Team(base, "Team Alpha", KEYS["Team Alpha"])
    A.api("GET", "/teams/me"); time.sleep(0.3)
    call(base, "POST", f"/admin/game/{gid}/start-auction", admin=admin)
    t_playing = None
    while t_playing is None:
        if A.api("GET", "/game/state")[1]["phase"] == "PLAYING": t_playing = time.time()
        else: time.sleep(0.005)
    A.wait_tick(1, settle=0)
    closed = [t for t, ev in A.auctions if ev["status"] == "CLOSED"]
    out = ((A.tick_time[1] - closed[-1]) * 1000, (A.tick_time[1] - t_playing) * 1000)
    call(base, "POST", f"/admin/game/{gid}/cancel", admin=admin)
    A.stop = True
    time.sleep(0.5)
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--server", default="http://localhost:8080")
    ap.add_argument("--admin-secret", default="changeme-local")
    ap.add_argument("--timing-games", type=int, default=4)
    a = ap.parse_args()
    teams = call(a.server, "GET", "/admin/teams", admin=a.admin_secret)[1]
    ids = [t["id"] for t in teams if t["name"] in KEYS]
    assert len(ids) == 2, "seeded demo teams not found; start the server with the local profile"
    gap = main_game(a.server, a.admin_secret, ids)
    time.sleep(1)
    gaps = [(gap, None)]
    for _ in range(a.timing_games):
        gaps.append(timing_game(a.server, a.admin_secret, ids))
    g1 = [g[0] for g in gaps]; g2 = [g[1] for g in gaps if g[1] is not None]
    report("F10 first-tick window", None,
           f"last CLOSED event -> tick 1 event (ms, tick interval 1000): min {min(g1):.0f} median {statistics.median(g1):.0f} max {max(g1):.0f}; "
           f"PLAYING seen by polling -> tick 1: {[round(x) for x in g2]}")
    need = ["F1", "F2", "F7", "F11a", "F12"]
    ok = all(RESULTS.get(f) is True for f in need)
    print("ALL FACTS HOLD" if ok else "FACTS FAILED: " + ", ".join(f for f in need if RESULTS.get(f) is not True))
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
