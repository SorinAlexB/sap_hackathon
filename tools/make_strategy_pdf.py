from reportlab.lib.pagesizes import A4, landscape
from reportlab.pdfgen import canvas
from reportlab.lib.colors import HexColor, white, black
from reportlab.lib.utils import simpleSplit

W, H = landscape(A4)
GREEN, DARK, SAND, ORANGE, GREY, BLUE, LIGHT = (HexColor(c) for c in
    ("#2f5d3f", "#1f2a24", "#f3ede0", "#c8873a", "#6b6b6b", "#3b5b7a", "#e8efe9"))
OUT = "/Users/sorinbirchi/sap_hackathon/docs/SpiceRush_Bot_Strategy.pdf"
c = canvas.Canvas(OUT, pagesize=(W, H))
c.setTitle("SpiceRush winner bot: the idea and why it is the best")


def header(title, sub, page):
    c.setFillColor(GREEN); c.rect(0, H - 58, W, 58, stroke=0, fill=1)
    c.setFillColor(white); c.setFont("Helvetica-Bold", 20); c.drawString(30, H - 34, title)
    c.setFont("Helvetica", 10.5); c.drawString(30, H - 50, sub)
    c.setFillColor(GREY); c.setFont("Helvetica", 8)
    c.drawRightString(W - 30, 16, f"SpiceRush bot · HackITall 2026 · page {page} of 3")


def wrap(text, x, y, w, size=8.5, font="Helvetica", color=DARK, lead=None):
    lead = lead or size * 1.3
    c.setFont(font, size); c.setFillColor(color)
    for line in simpleSplit(text, font, size, w):
        c.drawString(x, y, line); y -= lead
    return y


def box(x, y, w, h, title, lines=(), fill=SAND, edge=GREEN, tcolor=GREEN, size=8.3, bullet=True, body=DARK):
    """x,y = top-left. Returns bottom y."""
    c.setFillColor(fill); c.setStrokeColor(edge); c.setLineWidth(1.2)
    c.roundRect(x, y - h, w, h, 6, stroke=1, fill=1)
    c.setFillColor(tcolor); c.setFont("Helvetica-Bold", 10.5); c.drawString(x + 8, y - 15, title)
    ty = y - 29
    for ln in lines:
        ty = wrap(("• " if bullet else "") + ln, x + 8, ty, w - 16, size=size, color=body) - 2
    return y - h


def arrow(x1, y1, x2, y2, label="", color=GREY, both=False, lx=0, ly=0):
    import math
    c.setStrokeColor(color); c.setFillColor(color); c.setLineWidth(1.4)
    c.line(x1, y1, x2, y2)
    def head(xa, ya, xb, yb):
        a = math.atan2(yb - ya, xb - xa); s = 7
        p = c.beginPath(); p.moveTo(xb, yb)
        p.lineTo(xb - s * math.cos(a - 0.4), yb - s * math.sin(a - 0.4))
        p.lineTo(xb - s * math.cos(a + 0.4), yb - s * math.sin(a + 0.4)); p.close()
        c.drawPath(p, stroke=0, fill=1)
    head(x1, y1, x2, y2)
    if both: head(x2, y2, x1, y1)
    if label:
        c.setFont("Helvetica-Oblique", 7.8); c.setFillColor(color)
        c.drawCentredString((x1 + x2) / 2 + lx, (y1 + y2) / 2 + ly, label)


# ---------------- page 1: the architecture ----------------
header("The idea in one picture",
       "One exact copy of the server's maths (the \"digital twin\") drives every decision, live and in simulation", 1)

# left: live side
box(30, 515, 200, 62, "Real game server", ["Java server: auction, ticks, contracts, scoring",
                                             "Talks only through its REST API and event stream"], fill=white, edge=GREY, tcolor=DARK)
box(30, 405, 200, 152, "Live adapter  (bot/live)", [
    "Event stream that never drops an auction event, reconnects by itself",
    "Server-clock estimate: bids land just before the deadline",
    "Sends the first contracts the moment play starts (tick 0)",
    "Never orders twice, even if a request times out",
    "Safe to restart mid-game"], fill=LIGHT)
arrow(130, 453, 130, 405, "events  /  orders", both=True, lx=36)

# centre: decisions on top of the twin
cx = 268
box(cx, 515, 108, 150, "Auction", ["Value each store by forecast profit",
                                   "One late bid: visible high bid + a learned margin",
                                   "Guard: never end without a store"], size=7.8)
box(cx + 117, 515, 108, 150, "Supply", ["Longest contracts, cancelled 1 tick before expiry",
                                        "Renew with overlap, size to sales + buffer",
                                        "Never pay for stock that would overflow"], size=7.8)
box(cx + 234, 515, 108, 150, "Pricing", ["Search every price with the twin",
                                         "Profit now vs. rating gained for the rest of the game",
                                         "Empty shelf: park above R (no penalty)"], size=7.8)
box(cx, 335, 342, 105, "Digital twin  (bot/twin)", [
    "Exact copy of the server's arithmetic: customers, demand, ratings, deliveries, refunds, score",
    "Verified: identical to the real server on every tick of 5 replayed games (cash, ratings, stock, score)",
    "Learns the hidden settings (demand per customer, elasticity) from our own sales in ~3 ticks"],
    fill=GREEN, edge=GREEN, tcolor=white, size=8.2, body=white)
for xx in (cx + 54, cx + 171, cx + 288):
    arrow(xx, 335, xx, 365, color=GREEN)
c.setFont("Helvetica-Oblique", 7.8); c.setFillColor(GREEN); c.drawString(cx + 175, 347, "predicts the effect of every option")
# adapter <-> decisions
arrow(230, 400, 268, 400, color=BLUE)
arrow(268, 380, 230, 380, color=BLUE)
c.setFont("Helvetica-Oblique", 7); c.setFillColor(BLUE)
c.drawCentredString(249, 405, "views"); c.drawCentredString(249, 370, "orders")

# right: offline loop
rx = 640
box(rx, 515, 172, 92, "Simulator  (bot/sim)", ["Full games on the same twin, same decision code",
                                                 "20 teams x 1800 ticks in ~10 ms"], fill=white, edge=BLUE, tcolor=BLUE)
box(rx, 405, 172, 92, "Tournaments  (arena)", ["10 opponent styles, 9 map types",
                                                  "Paired A/B on identical seeds"], fill=white, edge=BLUE, tcolor=BLUE)
box(rx, 295, 172, 80, "Experiments + tuner", ["Each idea kept only if it measurably wins",
                                                "Result: params.best.json"], fill=white, edge=BLUE, tcolor=BLUE)
arrow(rx + 86, 423, rx + 86, 405, color=BLUE)
arrow(rx + 86, 313, rx + 86, 295, color=BLUE)
# tuned parameters back into the decisions, routed under the twin
c.setStrokeColor(BLUE); c.setLineWidth(1.4)
c.line(rx + 86, 215, rx + 86, 205); c.line(rx + 86, 205, cx + 171, 205)
arrow(cx + 171, 205, cx + 171, 230, color=BLUE)
c.setFont("Helvetica-Oblique", 7.8); c.setFillColor(BLUE)
c.drawString(cx + 180, 209, "tuned parameters go back into the decisions")

# bottom strip
c.setFillColor(SAND); c.roundRect(30, 40, W - 60, 140, 8, stroke=0, fill=1)
c.setFillColor(GREEN); c.setFont("Helvetica-Bold", 12); c.drawString(44, 162, "Why this shape")
cols = [("What we test is what we ship",
         "The live bot and the simulator call the very same decision code on the very same maths, so every "
         "simulated tournament result transfers to the real server. The replay cross-check proves it."),
        ("Decisions are computed, not guessed",
         "Instead of rules of thumb (\"bid 30% of cash\", \"price at 1.2 x cost\"), every bid, order and price is "
         "chosen by evaluating the exact consequences with the twin."),
        ("Robust where it matters",
         "Losing every store (DNQ) ranks a team below everyone, so a hard guard guarantees a store. "
         "The live layer survives timeouts, dropped streams and restarts (35 fault-injected games clean).")]
for i, (t, d) in enumerate(cols):
    x = 44 + i * 260
    c.setFillColor(DARK); c.setFont("Helvetica-Bold", 10); c.drawString(x, 140, t)
    wrap(d, x, 124, 240, size=9)
c.showPage()

# ---------------- page 2: the game, decision by decision ----------------
header("The logic, phase by phase",
       "What the bot decides at each moment of the game, and the rule of the game it exploits", 2)
phases = [
    ("LOBBY", GREY, ["Read the map: zones, stores, shelves, drills",
                     "Value every store with the twin: customers it will really get, given shared zones",
                     "Effective customers, not raw population: a store sharing a zone with 3 rivals gets a quarter"],
     "Store value is knowable before the first bid."),
    ("AUCTION", ORANGE, ["Bid once, at the last safe moment: rivals cannot answer (deadlines never extend)",
                         "Amount = visible high bid + margin learned from rivals' late bids, capped by the store's worth",
                         "Never above 1 + richest rival's cash: that bid can't lose",
                         "No store yet and few left: cheap attempts, then whatever it takes"],
     "Winner pays its own bid; leaders can't raise; DNQ is fatal."),
    ("TICK 0", BLUE, ["The instant play starts, sign the first contracts (polls every 20 ms)",
                      "Price empty shelves at R + 1: zero demand, so zero rating penalty",
                      "Check the real game length against the server's contract limit"],
     "First delivery is tick 2 at best; a late order loses a tick."),
    ("EVERY TICK", GREEN, ["Supply: longest contracts, cancel 1 tick before expiry, overlap renewals",
                           "Never let a delivery overflow the shelf (it is paid for and destroyed)",
                           "Price: search all prices; weigh profit now against rating for the rest of the game",
                           "Infer rival prices from public rating changes; calibrate demand"],
     "Refund counts one tick more than the deliveries left."),
    ("LAST TICKS", DARK, ["Last contract overruns the final tick: it is scored at its refund value",
                          "Final tick: price against the stock's salvage value (cheapest list price)",
                          "Stop ordering what cannot deliver in time"],
     "Score = cash + stock x cheapest price + live contract refunds."),
]
bw, gap, top = 150, 12, 515
for i, (name, col, lines, rule) in enumerate(phases):
    x = 30 + i * (bw + gap)
    c.setFillColor(col); c.roundRect(x, top - 30, bw, 30, 6, stroke=0, fill=1)
    c.setFillColor(white); c.setFont("Helvetica-Bold", 12); c.drawCentredString(x + bw / 2, top - 20, name)
    if i < len(phases) - 1:
        arrow(x + bw + 1, top - 15, x + bw + gap - 1, top - 15, color=GREY)
    c.setFillColor(white); c.setStrokeColor(col); c.setLineWidth(1.2)
    c.roundRect(x, 215, bw, top - 40 - 215, 6, stroke=1, fill=1)
    y = top - 55
    for ln in lines:
        y = wrap("• " + ln, x + 7, y, bw - 14, size=9, lead=11.2) - 4
    c.setFillColor(SAND); c.roundRect(x + 5, 221, bw - 10, 62, 5, stroke=0, fill=1)
    c.setFillColor(col); c.setFont("Helvetica-Bold", 7.5); c.drawString(x + 11, 272, "RULE IT EXPLOITS")
    wrap(rule, x + 11, 260, bw - 22, size=8.5, font="Helvetica-Oblique")
c.setFillColor(LIGHT); c.roundRect(30, 40, W - 60, 160, 8, stroke=0, fill=1)
c.setFillColor(GREEN); c.setFont("Helvetica-Bold", 12); c.drawString(44, 180, "The three facts from the server source that most teams will miss")
facts = ["1. Cancelling a contract one tick before it ends refunds one more tick than it still delivers: "
         "cost per delivered unit drops from 1.25x to 1.13x list price (5-tick contracts). Verified live: refund 288.",
         "2. Rival cash is public during the auction and a bid above your balance is rejected, so "
         "1 + the richest rival's cash is a bid that cannot lose.",
         "3. A shelf priced at or above R has zero willing demand, which counts as no stockout: an empty store loses no rating."]
y = 158
for f in facts:
    y = wrap(f, 44, y, W - 90, size=10, lead=13) - 9
wrap("All three were verified on a running server before the bot was built on them (tools/verify_facts.py).", 44, 58, W - 90,
     size=8.5, font="Helvetica-Oblique", color=GREY)
c.showPage()

# ---------------- page 3: why it is the best ----------------
header("Why this is the best approach",
       "Compared with the alternatives, and measured: every claim below comes from paired tests or real-server games", 3)
# comparison table
cols_x = [30, 160, 360, 520]
rows = [("Approach", "How it decides", "Weakness", "Our tests"),
        ("Reference bot", "Bid 30% of cash, one contract, price 1.2 x cost",
         "Stops bidding after one try; sells below real cost", "Often no store (DNQ)"),
        ("Fixed fraction of value (Economist)", "Bid up to 0.4 x value, price (R+c)/2",
         "Ignores visible bids and timing; can't adapt", "Ours wins 12/12 on default map"),
        ("Tiers + urgency (our first idea)", "Rank stores by population tier, raise urgency late",
         "Raw population misranks shared zones; no price rule", "Kept the urgency idea as the DNQ guard"),
        ("Machine learning / RL", "Learn a policy from many games",
         "Rules are known and deterministic: an exact model beats a learned guess; needs huge data",
         "Not needed: exact twin + tuning"),
        ("Ours: digital twin", "Compute each decision's exact effect",
         "Rival snipers after our bid untested in simulation", "Wins 507/576, 0 DNQ")]
ty = 505
for r, row in enumerate(rows):
    hgt = 44 if r else 22
    if r == 0:
        c.setFillColor(GREEN); c.rect(30, ty - hgt + 6, 560, hgt, stroke=0, fill=1)
    elif r == len(rows) - 1:
        c.setFillColor(SAND); c.rect(30, ty - hgt + 6, 560, hgt, stroke=0, fill=1)
    for j, cell in enumerate(row):
        w = (cols_x[j + 1] if j + 1 < len(cols_x) else 590) - cols_x[j] - 8
        font = "Helvetica-Bold" if r == 0 or j == 0 else "Helvetica"
        wrap(cell, cols_x[j] + 5, ty - 6, w, size=8.6, font=font, color=white if r == 0 else DARK, lead=10.5)
    c.setStrokeColor(HexColor("#d9d2c3")); c.setLineWidth(0.5); c.line(30, ty - hgt + 6, 590, ty - hgt + 6)
    ty -= hgt

# measured edges bar chart
bx, by = 625, 505
c.setFillColor(GREEN); c.setFont("Helvetica-Bold", 11); c.drawString(bx, by, "Measured edges (paired A/B)")
c.setFont("Helvetica", 7.8); c.setFillColor(GREY); c.drawString(bx, by - 12, "net-worth gain from each idea, same seeds")
bars = [("Rating-aware pricing", 5.9, "+12% in long games"), ("Cancel 1 tick early", 5.3, "+10% in short games"),
        ("Contracts up to 40 ticks", 3.8, "vs 12"), ("No overbid on drills", 2.4, "")]
y = by - 34
for name, v, note in bars:
    c.setFillColor(DARK); c.setFont("Helvetica", 8.2); c.drawString(bx, y + 9, name)
    c.setFillColor(GREEN); c.rect(bx, y - 4, v * 15, 10, stroke=0, fill=1)
    c.setFillColor(DARK); c.setFont("Helvetica-Bold", 8.2); c.drawString(bx + v * 15 + 4, y - 3, f"+{v}%")
    c.setFillColor(GREY); c.setFont("Helvetica-Oblique", 7.4); c.drawString(bx + v * 15 + 36, y - 3, note)
    y -= 30
c.setFillColor(ORANGE); c.setFont("Helvetica-Bold", 9); c.drawString(bx, y + 6, "Bug fixes found by testing")
for t in ("Auction overpaying: scarce-store wins 0-2 -> 2-15 of 16",
          "Small shelves, 30 ticks: net worth 70k -> 179k",
          "Short games: 42k -> 86k; calibration 2% -> 94% confident"):
    y = wrap("• " + t, bx, y - 8, 190, size=7.9) + 4

# results strip
c.setFillColor(GREEN); c.roundRect(30, 40, W - 60, 150, 8, stroke=0, fill=1)
c.setFillColor(white); c.setFont("Helvetica-Bold", 12); c.drawString(44, 170, "Results")
stats = [("1st", "in every real-server game\n(8 teams: 342k vs 195k)"),
         ("507 / 576", "simulated wins vs 10 opponent\nstyles on 8 map types"),
         ("0", "games ending without a store\n(the one fatal outcome)"),
         ("100%", "tick-by-tick match between\nsimulator and real server"),
         ("35", "fault-injected real games clean\n(timeouts, dropped streams)")]
for i, (big, small) in enumerate(stats):
    x = 44 + i * 156
    c.setFont("Helvetica-Bold", 22); c.drawString(x, 128, big)
    c.setFont("Helvetica", 8.4)
    for k, ln in enumerate(small.split("\n")):
        c.drawString(x, 110 - k * 11, ln)
c.setFont("Helvetica-Oblique", 8); c.setFillColor(HexColor("#dfe8e1"))
c.drawString(44, 56, "Known limits: bids placed after ours by real snipers are untested in simulation (no simulated opponent does it); "
             "the parallel auction mode is not supported;")
c.drawString(44, 45, "with extreme store scarcity the bot deliberately overpays to guarantee a store. Ask the organisers for game length and auction mode.")
c.showPage()
c.save()
print("written", OUT)
