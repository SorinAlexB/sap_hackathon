#!/usr/bin/env python3
"""Generate test maps that follow the organisers' generator settings (game-server/.../generation.json).

  python3 tools/mapgen.py --players 20 --seed 1 --out maps            # one map, 'competition' size
  python3 tools/mapgen.py --all --out maps                            # every preset below

Each map is written twice: <name>.zip (upload with POST /admin/map/upload: map.yaml, stores.yaml,
zones.yaml, suppliers.yaml) and <name>.json (the simulator's MapSpec used by bot/sim and bot/cmd/tourney).
Standard library only.
"""
import argparse, json, os, random, zipfile

# generation.json: 3 stores/player, 335 population/player (+-37% per zone), ~4 stores per zone,
# 79% single-zone / 21% two-zone stores, 7 suppliers at base price 22 (+-20%), supplier capacity
# 1.13 x population x demandPerCustomer (1.66).
STORES_PER_PLAYER, POP_PER_PLAYER, POP_VAR = 3, 335, 0.37
TARGET_PER_ZONE, TWO_ZONE_SHARE = 4, 0.21
SUPPLIERS, BASE_PRICE, PRICE_VAR, CAP_MULT, DPC, CAP_VAR = 7, 22, 0.20, 1.13, 1.66, 0.20
SHELF_FACTOR = 2.0   # shelf ~ 2 x a store's average demand share (the bundled map averages 350 for ~110 units)

WORDS_A = ["Goldsand", "Dustveil", "Addax", "Sandgrouse", "Aloe", "Sunstone", "Juniper", "Cinder", "White Cliff", "Ginger",
           "Basalt", "Duneshade", "Ashfall", "Gazelle", "Heat Haze", "Mesquite", "Sandfire", "Creosote", "Badlands", "Mirage",
           "Mesa", "Malachite", "Amber", "Saltglass", "Lantern", "Dawnfire", "Frankincense", "Ember", "Saffron", "Ochre"]
WORDS_B = ["Trading Post", "Trade Depot", "Dry Goods", "Caravan Market", "Water Market", "Night Market", "Salt Shop",
           "Outfitter", "Waystation", "Supply Counter", "Provision House", "Market Hall", "Exchange", "Spice Vault"]
ZONE_B = ["Ridge", "Basin", "Refuge", "Reach", "Hollow", "Pass", "Plateau", "Cistern"]


def names(rng, words_a, words_b, n):
    pool = [f"{a} {b}" for a in words_a for b in words_b]
    rng.shuffle(pool)
    out = []
    for i in range(n):
        base = pool[i % len(pool)]
        out.append(base if i < len(pool) else f"{base} {i // len(pool) + 1}")
    return out


def build(players, seed, stores=None, zones=None, two_zone=TWO_ZONE_SHARE, pop_scale=1.0, shelf=None,
          cap_scale=1.0, prices=None, big_zone=False, hub_zones=0, name="map"):
    rng = random.Random(seed)
    n_stores = stores or STORES_PER_PLAYER * players
    two = [rng.random() < two_zone for _ in range(n_stores)]
    memberships = sum(2 if t else 1 for t in two)
    n_zones = zones or max(1, round(memberships / TARGET_PER_ZONE))
    n_zones = min(n_zones, n_stores)
    zone_of = [[] for _ in range(n_stores)]
    members = [[] for _ in range(n_zones)]
    order = list(range(n_stores))
    rng.shuffle(order)
    for k, s in enumerate(order):              # first pass: every zone gets stores, round-robin
        z = k % n_zones
        zone_of[s].append(z)
        members[z].append(s)
    for s in range(n_stores):                  # second zone for the two-zone stores
        extra = hub_zones if hub_zones else 1
        if two[s] or hub_zones:
            for _ in range(extra):
                free = [z for z in range(n_zones) if z not in zone_of[s]]
                if not free:
                    break
                z = rng.choice(free)
                zone_of[s].append(z)
                members[z].append(s)
    total_pop = players * POP_PER_PLAYER * pop_scale
    w = [1 + rng.uniform(-POP_VAR, POP_VAR) for _ in range(n_zones)]
    pops = [max(20, round(total_pop * x / sum(w))) for x in w]
    if big_zone:
        pops[0] = max(pops[0], 2000)
    share = [0.0] * n_stores
    for z, ms in enumerate(members):
        for s in ms:
            share[s] += pops[z] * DPC / max(1, len(ms))
    shelves = []
    for s in range(n_stores):
        shelves.append(rng.randrange(40, 81) if shelf == "tiny" else min(600, max(100, round(SHELF_FACTOR * share[s] / 10) * 10)))
    price_list = prices or [round(BASE_PRICE * (1 + rng.uniform(-PRICE_VAR, PRICE_VAR))) for _ in range(SUPPLIERS)]
    total_cap = sum(pops) * DPC * CAP_MULT * cap_scale
    cw = [1 + rng.uniform(-CAP_VAR, CAP_VAR) for _ in price_list]
    caps = [max(10, round(total_cap * x / sum(cw))) for x in cw]
    sn, zn = names(rng, WORDS_A, WORDS_B, n_stores), names(rng, WORDS_A, ZONE_B, n_zones)
    sup_names = names(rng, WORDS_A, ["Supply Cooperative", "Caravan", "Spice Company", "Trade Combine"], len(price_list))
    return {"name": name,
            "stores": [{"name": sn[i], "shelf": shelves[i]} for i in range(n_stores)],
            "zones": [{"name": zn[z], "pop": pops[z], "stores": sorted(members[z])} for z in range(n_zones)],
            "suppliers": [{"name": sup_names[i], "price": price_list[i], "cap": caps[i]} for i in range(len(price_list))]}


def duel():
    return {"name": "duel", "stores": [{"name": "North Market", "shelf": 400}, {"name": "South Market", "shelf": 400}],
            "zones": [{"name": "Central Basin", "pop": 600, "stores": [0, 1]}],
            "suppliers": [{"name": f"Drill {i}", "price": 18 + i, "cap": 400} for i in range(4)]}


PRESETS = {  # name -> (players that sets the population, builder)
    "default": lambda s: build(8, s, name="default"),
    "competition": lambda s: build(20, s, name="competition"),
    "drought": lambda s: build(8, s, cap_scale=0.15, name="drought"),
    "famine": lambda s: build(8, s, stores=6, name="famine"),
    "glut": lambda s: build(16, s, stores=48, zones=16, two_zone=0.1, name="glut"),
    "bigzone": lambda s: build(8, s, zones=8, big_zone=True, hub_zones=2, name="bigzone"),
    "tinyshelves": lambda s: build(8, s, shelf="tiny", name="tinyshelves"),
    "spread": lambda s: build(8, s, prices=[6, 30, 32, 34, 36, 38, 40], name="spread"),
    "duel": lambda s: duel(),
}
TEAMS = {"default": 8, "competition": 20, "drought": 8, "famine": 8, "glut": 16, "bigzone": 8, "tinyshelves": 8, "spread": 8, "duel": 2}


def write(m, out):
    os.makedirs(out, exist_ok=True)
    name = m["name"]
    m.setdefault("teams", TEAMS.get(name, max(2, len(m["stores"]) // 3)))
    json.dump(m, open(os.path.join(out, name + ".json"), "w"), indent=1)
    with zipfile.ZipFile(os.path.join(out, name + ".zip"), "w") as z:
        z.writestr("map.yaml", f"name: {name}\ndescription: generated test map {name}\n")
        z.writestr("stores.yaml", "stores:\n" + "".join(f"  - name: {s['name']}\n    shelfCapacity: {s['shelf']}\n" for s in m["stores"]))
        zl = "zones:\n"
        for zn in m["zones"]:
            zl += f"  - name: {zn['name']}\n    population: {zn['pop']}\n    stores:\n"
            zl += "".join(f"      - {m['stores'][i]['name']}\n" for i in zn["stores"])
        z.writestr("zones.yaml", zl)
        z.writestr("suppliers.yaml", "suppliers:\n" + "".join(
            f"  - name: {s['name']}\n    productCategory: PRODUCE\n    qualityTier: STANDARD\n    pricePerUnit: {s['price']}\n    capacityPerTick: {s['cap']}\n"
            for s in m["suppliers"]))


def stats(m):
    return (f"{m['name']}: {len(m['stores'])} stores, {len(m['zones'])} zones, pop {sum(z['pop'] for z in m['zones'])}, "
            f"capacity {sum(s['cap'] for s in m['suppliers'])}, mean shelf {sum(s['shelf'] for s in m['stores'])/len(m['stores']):.0f}, "
            f"prices {sorted(s['price'] for s in m['suppliers'])}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--players", type=int, default=8)
    ap.add_argument("--seed", type=int, default=1)
    ap.add_argument("--preset", default="")
    ap.add_argument("--all", action="store_true")
    ap.add_argument("--out", default="maps")
    a = ap.parse_args()
    if a.all:
        for k, f in PRESETS.items():
            m = f(a.seed); write(m, a.out); print(stats(m), f"(teams {TEAMS[k]})")
    elif a.preset:
        m = PRESETS[a.preset](a.seed); write(m, a.out); print(stats(m))
    else:
        m = build(a.players, a.seed, name=f"players{a.players}-seed{a.seed}"); write(m, a.out); print(stats(m))


if __name__ == "__main__":
    main()
