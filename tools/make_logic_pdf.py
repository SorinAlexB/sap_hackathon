#!/usr/bin/env python3
"""Build docs/SpiceRush_Bot_Logic_and_Math.pdf: the bot's logic, strategy and the maths/statistics behind it."""
import os
from reportlab.lib.pagesizes import A4
from reportlab.lib.colors import HexColor, white
from reportlab.lib.styles import getSampleStyleSheet, ParagraphStyle
from reportlab.lib.units import mm
from reportlab.platypus import (SimpleDocTemplate, Paragraph, Spacer, Table, TableStyle, PageBreak, KeepTogether)

GREEN, SAND, DARK, GREY, ORANGE = HexColor("#2f5d3f"), HexColor("#f3ede0"), HexColor("#1f2a24"), HexColor("#6b6b6b"), HexColor("#c8873a")
OUT = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "docs", "SpiceRush_Bot_Logic_and_Math_v3.pdf")

ss = getSampleStyleSheet()
H1 = ParagraphStyle("H1", parent=ss["Heading1"], textColor=GREEN, fontSize=17, spaceAfter=6, spaceBefore=4)
H2 = ParagraphStyle("H2", parent=ss["Heading2"], textColor=GREEN, fontSize=12.5, spaceBefore=9, spaceAfter=3)
B = ParagraphStyle("B", parent=ss["BodyText"], fontSize=9.4, leading=12.6, textColor=DARK, spaceAfter=4)
SM = ParagraphStyle("SM", parent=B, fontSize=8.4, leading=11, textColor=GREY)
F = ParagraphStyle("F", parent=B, fontName="Courier", fontSize=8.8, leading=11.6, leftIndent=10, backColor=SAND,
                   borderPadding=(4, 6, 4, 6), spaceBefore=3, spaceAfter=7)
WHY = ParagraphStyle("WHY", parent=B, leftIndent=8, borderColor=ORANGE, borderWidth=0, textColor=DARK, fontSize=9)


def p(t, s=B): return Paragraph(t, s)
def f(t): return Paragraph(t.replace("\n", "<br/>"), F)
def why(t): return Paragraph("<font color='#c8873a'><b>Why: </b></font>" + t, WHY)


def table(rows, widths, head=True):
    t = Table([[Paragraph(str(c), SM if r else ParagraphStyle("th", parent=SM, textColor=white, fontName="Helvetica-Bold"))
                for c in row] for r, row in enumerate(rows)], colWidths=widths)
    st = [("VALIGN", (0, 0), (-1, -1), "TOP"), ("LINEBELOW", (0, 0), (-1, -1), 0.4, HexColor("#d9d2c3")),
          ("TOPPADDING", (0, 0), (-1, -1), 3), ("BOTTOMPADDING", (0, 0), (-1, -1), 3)]
    if head:
        st.append(("BACKGROUND", (0, 0), (-1, 0), GREEN))
    t.setStyle(TableStyle(st))
    return t


def footer(c, d):
    c.saveState(); c.setFont("Helvetica", 7.5); c.setFillColor(GREY)
    c.drawString(18 * mm, 10 * mm, "SpiceRush bot v3 · logic, strategy, maths and statistics")
    c.drawRightString(A4[0] - 18 * mm, 10 * mm, f"page {d.page}")
    c.restoreState()


s = []
s += [p("SpiceRush bot v3: logic, strategy, maths and statistics", H1),
      p("How the bot decides, why each decision is right for this game, and how every claim was tested. "
        "Symbols: <i>T</i> playing ticks (500 in the competition), <i>R</i> reservation price, <i>c</i> cost per "
        "delivered unit, <i>p</i> selling price, <i>r</i> store rating, <i>d</i> contract length.", SM),
      p("What is new in v3 (compared with v2)", H2),
      table([["Area", "v2", "v3", "Evidence"],
             ["Auction opportunity cost", "later stores priced at rho x ref, capped by the richest rival's cash",
              "each simulated rival purchase spends that rival's cash (budget depletion)",
              "+5.1% net worth; 7 of 9 cells significantly better (64 paired games each)"],
             ["How a change is judged", "bootstrap interval per cell, adoption rule by hand",
              "one loss: growth + hinge vs best rival + CVaR tail; Benjamini-Hochberg; power-sized samples",
              "catches lucky results: e.g. CMA-ES and PSRO winners rejected on held-out data"],
             ["Parameter search", "random search + successive halving", "separable CMA-ES, common random numbers, racing",
              "in-sample gains failed the held-out gate (winner's curse): defaults kept"],
             ["Robustness to strong teams", "tested against our own bots",
              "empirical game + Nash (fictitious play) + 3 PSRO iterations",
              "bot is a pure equilibrium of the original pool; aggressive variants beat copies of it but fail the tail gate"],
             ["Network", "localhost only", "rehearsed at 150 +- 50 ms latency", "1st, all bids landed"],
             ["Rejected after testing", "-", "portfolio penalties, budget pacing",
              "worse tails / -12 to -15% against late snipers"]],
            [30 * mm, 40 * mm, 54 * mm, 50 * mm]),
      Spacer(1, 4),
      p("v3 versus v2 on identical seeds (500 ticks, 9 maps, 3 opponent fields, 432 paired games): loss 0.011 vs 0.146; "
        "v2 significantly worse on the competition-sized map (-9.9% mixed, -2.2% smart); mean net worth higher in every "
        "field; no game without a store.", SM),
      p("1. The core idea: an exact model of the game", H2),
      p("The server's source code defines every rule as arithmetic. The bot contains a line-by-line copy of that "
        "arithmetic (the <b>digital twin</b>, <font face='Courier'>bot/twin</font>): customers, demand, deliveries, "
        "contract activation, ratings, refunds and score, with the server's exact rounding (Java <font face='Courier'>"
        "Math.round</font> = floor(x+0.5)). Every decision is then made by <b>evaluating its exact consequences</b> with "
        "the twin instead of by rules of thumb."),
      why("the game is deterministic and fully specified, so an exact model is strictly better than any learned or "
          "approximate one. It was checked against the real server by replaying recorded games tick by tick: cash, "
          "ratings, stock and final scores were identical on every tick in 6 games (up to 8 teams and 500 ticks)."),
      p("2. The game model the bot uses", H2),
      p("<b>Customers and demand.</b> A zone's population is shared among its owned stores by rating; demand falls "
        "linearly with price and is zero at the reservation price:"),
      f("customers_s = round( pop_z * r_s / sum of ratings of owned stores in z )\n"
        "pool_s      = round( customers_s * DPC )            DPC = demand per customer (1.5 default)\n"
        "R           = K * average listed drill price         K = 3 default -> R = 65.57 on the Default map\n"
        "willing_s   = round( pool_s * max(0, 1 - p/R) )\n"
        "sold_s      = min( willing_s, stock_s )"),
      p("<b>Ratings.</b> Each tick, one shared rating per store moves by a fulfilment term and a price term, clamped to "
        "[0.5, 5]:"),
      f("fulfilment = (sold/willing - 0.8) * (0.02 if >= 0 else 0.05)     range [-0.04, +0.004]\n"
        "price      = 0.05 * (zoneAvg - p) / zoneAvg    (sales-weighted average, only if >= 2 stores sold)"),
      p("<b>Score.</b> Net worth = cash + shelf stock x cheapest list price + refund value of live contracts. "
        "Money paid for stores is gone; it is not an asset."),
      p("3. Three properties of the rules the strategy exploits", H2),
      table([["Property (verified on a live server)", "Maths", "Consequence"],
             ["Cancelling an ACTIVE contract refunds one tick more than it still delivers",
              "refund = 0.8 x cost x (d - (t - start)); deliveries left = d - (t - start) - 1",
              "Cancel one tick before expiry: cost per delivered unit falls from d/(d-1) to 0.8 + 0.2d/(d-2) "
              "(5-tick: 1.25 to 1.13 x list price). Measured +5.3% net worth."],
             ["A bid above your balance is rejected, and rival cash is public during the auction",
              "win-for-sure bid = 1 + max cash of rivals with a free slot",
              "An upper bound that can never lose; the bot never bids above it."],
             ["Price >= R gives zero willing demand, and zero demand is not a stockout",
              "willing = 0 -> fulfilment term = 0",
              "An empty shelf is parked at ceil(R)+1 and loses no rating while waiting for stock."]],
            [52 * mm, 58 * mm, 64 * mm]),
      PageBreak()]

# ---------------- auction ----------------
s += [p("4. Auction: winning stores at the right price", H1),
      p("Each store is auctioned once, the highest bid pays its own bid, deadlines never extend, the leader cannot "
        "raise, and at most 2 stores per team. Losing every store (DNQ) ranks a team below everyone, whatever its "
        "score. The policy has four layers."),
      p("4.1 Value of a store (forecast profit)", H2),
      p("For each store the twin computes the expected customers it will really get, given which neighbours are "
        "already owned and the probability <i>q</i> that a not-yet-auctioned neighbour will be owned "
        "(<i>q</i> = open slots / stores left). With unit cost <i>c</i> and the profit-maximising price <i>p*</i>:"),
      f("p*      = argmax_p (p - c) * min(shelf, willing(p))      (integer search; ~ (R + c)/2 when supply is ample)\n"
        "Pi_s    = (p* - c) * sold(p*) * (T - 2)                   (forecast profit over the game)\n"
        "second store: marginal value = Pi(both) - Pi(first)     (cannibalisation in shared zones is automatic)"),
      why("raw population misranks stores: a store sharing a zone with three rivals gets about a quarter of it. "
          "Effective customers fix this (in the strategy-PDF example, store D is worth twice store B although both "
          "cover 300 people)."),
      p("4.2 Market reference price (competitive equilibrium with budgets)", H2),
      f("N        = free slots of teams that can still bid\n"
        "Pi_m     = value of the (N+1)-th best remaining store   (the first one that will go unsold)\n"
        "surplus  = max(0, Pi_s - Pi_m)\n"
        "mu       = min(1, total spendable cash / sum of the top-N surpluses)\n"
        "ref_s    = mu * surplus_s"),
      p("In short games <i>mu</i> = 1 and prices are surpluses; in long games profits dwarf cash and <i>mu</i> &lt; 1 "
        "scales spending to the budgets. A running ratio <i>rho</i> = EWMA(winning price / ref, weight 0.3) tracks how "
        "hard the field actually bids."),
      p("4.3 Ceiling: value minus the opportunity cost of waiting (Monte Carlo)", H2),
      f("ceiling_s = min( Pi_s - E[ best later surplus ],  cash - working-capital reserve )\n"
        "E[...] estimated over 48 random orders of the remaining stores, later stores priced at rho * ref\n"
        "rival depletion: in each sampled future the richest rival with a free slot sets the price and pays it,\n"
        "                 so later stores get cheaper as rivals run out of cash"),
      why("buying a store uses one of only two slots. Paying more than the surplus we could get from a later store is "
          "a loss even if the store is profitable. The auction order is unpredictable (a hash-set order in the server), "
          "so it is sampled rather than assumed. Modelling rivals' budgets being spent (budget-constrained sequential "
          "auction theory: the opportunity cost of spending now) was worth +5.1% net worth, significant in 7 of 9 cells."),
      p("4.4 Execution: one late shot plus a learned margin", H2),
      f("shot time  : MsLeft <= SafeMs + 100 ms     SafeMs = p99 round-trip + 150 ms (+250 ms until 3 rounds seen)\n"
        "bid        = min( ceiling, 1 + richest rival cash, highBid + 1 + cover )\n"
        "cover      = Aggr * quantile_0.8( late jumps )     late jump = final high bid - high bid at our shot time\n"
        "             (before 3 observations: 5% of the ceiling)      Aggr = 4"),
      p("The server clock is estimated from the first sight of each round: delta = local receive time - (deadline - "
        "round length) is an upper bound of the clock offset plus latency; its minimum over rounds converges, and the "
        "estimate is shifted half a round trip later so errors make us bid early, never late."),
      why("bidding at the last safe moment means rivals cannot answer (no extensions). The only risk is a rival who bids "
          "even later; the bot measures that risk from the data (the late-jump distribution) instead of guessing it. "
          "Before this change the bot paid 65-80k per store while rivals paid 3-6; famine-map wins rose from 0-2 to "
          "10-15 of 16."),
      p("4.5 Never end without a store (the DNQ guard)", H2),
      f("must-win  if  we own 0 stores  and  stores left - rivals' free slots < 2\n"
        "danger    = clamp( (storeless teams - stores left) / stores left, 0, 1 )     (1 on the last store)\n"
        "hard cap  = cash - min(reserve, 25% of cash)\n"
        "bid       = hardCap * (1 - 0.8 * (1 - danger)),  at least highBid + 1 + cover\n"
        "if late bidders were seen: a single shot at the last safe moment (a leader cannot raise, so leading early is a trap)"),
      why("DNQ is the one unrecoverable outcome, so the guard is insurance priced by the real danger. Against seven "
          "late snipers on a 6-store map it went from 50/50 games without a store to 0/50."),
      PageBreak()]

# ---------------- supply & pricing ----------------
s += [p("5. Supply: buying stock at the lowest cost per unit sold", H1),
      f("cost per delivered unit  = offer * d/(d-1)                 (kept to the end)\n"
        "                         = offer * (0.8 + 0.2 d/(d-2))     (cancelled one tick early)\n"
        "order quantity           = expected sales + buffer, capped by free shelf space at delivery\n"
        "contract length          = min(40, server cap)  (cap = 10% of T = 50 at T = 500)"),
      p("<b>Rolling contracts.</b> Each contract is cancelled right after its second-to-last delivery when that last "
        "delivery is not needed, and replaced so the new one delivers the very next tick (one tick of overlap). "
        "A contract is never cancelled before its first delivery, and an expiring delivery is cancelled when less than "
        "half of it would fit on the shelf: units beyond the shelf are destroyed after being paid for."),
      p("<b>Drill choice (merit order).</b> Drills are sorted by price; the bot uses the cheapest with free capacity. "
        "When a cheap drill is contested and the next drill costs at least 20% more, it offers 20% of the gap above list "
        "(queue priority is the offered price): measured +17% on a map with one very cheap drill."),
      p("<b>Last ticks.</b> The final contract overruns the last tick by one, so it is scored at its refund value; "
        "on the final tick, stock is priced against its salvage value (cheapest list price)."),
      p("6. Pricing: profit now versus rating for the rest of the game", H1),
      p("For one tick with ample stock the profit-maximising price of a linear demand curve is"),
      f("max_p (p - c) * pool * (1 - p/R)   ->   p* = (R + c)/2       (R = 65.6, c = 20.4  ->  p* = 43)"),
      p("But a lower price raises the store's rating, which raises its share of every future customer, and ratings "
        "never decay. The bot treats rating as an asset: for every integer price it simulates the local zone forward "
        "(own and rival ratings evolve by the twin's rules) over the remaining horizon and picks the price with the "
        "highest total profit. Approximately:"),
      f("p ~ (R + c)/2 - lambda * 0.05 * R / (2 * zoneAvg * customers * DPC)\n"
        "lambda = money value of one rating point = profit per customer * customers gained * ticks left"),
      p("So the bot undercuts in long games (e.g. 31 instead of 41 at 1800 ticks against rivals at 43) and converges "
        "to the static optimum near the end. When stock is short it raises the price until willing demand equals the "
        "stock (same units sold at a higher margin, no stockout); when the shelf is empty it parks at ceil(R)+1."),
      why("measured +5.9% net worth overall and +12% in long games versus pricing for the current tick only."),
      p("7. Estimation: learning what the API does not show", H2),
      p("<b>Demand settings (maximum likelihood on a grid).</b> Every tick where sales were not limited by stock is an "
        "exact integer equation; sold-out ticks give inequalities:"),
      f("sold = sum_z round( round(customers_z * DPC) * (1 - p/(K * avg)) )        (unconstrained ticks)\n"
        "willing >= sold                                                         (sold-out ticks)\n"
        "grid: DPC in [1.0, 3.0] step 0.01, K in [1.5, 6] step 0.25; pick zero mismatches, ties toward the announcement"),
      p("Real server, true DPC 1.66 while the bot was told 1.5: identified by tick 3, confident in 94% of ticks."),
      p("<b>Rival prices (inverse problem).</b> Rival prices are hidden but every rating is public. Our own rating "
        "change minus our known fulfilment term is our price term, which reveals the zone's average selling price; a "
        "rival's rating change then reveals its price:"),
      f("zoneAvg = p_own / (1 - priceTerm_own / 0.05)\n"
        "p_rival = zoneAvg * (1 - (dr_rival - fulfilment_rival) / 0.05)    (smoothed, clamped to [1, R+1])"),
      p("<b>Game length.</b> Not in the API: at the start of play the bot submits an over-long contract, which the "
        "server rejects for free with \"limit of N ticks\", and checks N against <font face='Courier'>--ticks</font>."),
      p("<b>Between rounds.</b> With <font face='Courier'>--memory</font> the late-jump distribution, rho and the "
        "calibrated demand carry over to the next round (only if the map and team count are within 25%): better or "
        "equal in 12 of 12 test cells, up to +17%."),
      PageBreak()]

# ---------------- statistics ----------------
s += [p("8. How it was tested: statistics and validation", H1),
      p("8.1 A simulator that is the real game", H2),
      p("The simulator plays full games (auction with latency, cooldowns and deadlines, then every tick) on the twin. "
        "Because the twin is verified identical to the server, simulated results transfer to the server; the same "
        "decision code runs in both. A 20-team, 1800-tick game takes about 10 ms, which makes thousands of games cheap."),
      p("8.2 Paired A/B tests with bootstrap confidence intervals", H2),
      p("Every change was tested as a <b>paired</b> comparison: variant A and variant B play the <b>same</b> seeds, "
        "maps, seats and opponents; only the candidate's parameter differs. Pairing removes the large between-game "
        "variance (map luck, store luck), so small effects become measurable with few games."),
      f("gain_i = (networth_B,i - networth_A,i) / networth_A,i         one value per paired game i\n"
        "mean gain = average(gain_i)\n"
        "95% CI    = 2.5% and 97.5% percentiles of the mean over 4000 bootstrap resamples of the gain_i"),
      p("Adoption rule: keep a change only if the interval is above 0 in at least half of the test cells "
        "(map x opponent field) and below 0 in none, and it never adds a game without a store. Changes that act only in "
        "specific situations (e.g. only when snipers are present) are kept if they are positive there and exactly "
        "neutral elsewhere."),
      p("8.3 Opponent populations", H2),
      table([["Field", "Opponents", "Purpose"],
             ["mixed", "10 styles: reference bot, Economist, sniper, rating builder, supply hog, maniac, dumper, "
                       "cheapskate, tier+urgency, late sniper", "breadth: many behaviours at once"],
             ["smart", "tier+urgency, sniper, supply hog, rating builder", "competent, value-aware rivals"],
             ["snipers", "late snipers (bid blind in the last 60-160 ms with the lowest latency) + strong bots",
              "the attack a last-moment bidder is weakest to"],
             ["self", "copies of our own bot + one variant", "equilibrium check: does the strategy collapse margins?"]],
            [20 * mm, 104 * mm, 50 * mm]),
      p("Opponent parameters are jittered +-15% per seed so tuning cannot overfit one fixed rival; seats are shuffled "
        "per seed. Maps come from a generator that follows the organisers' own settings (stores, population, drills, "
        "shelves), plus stress maps: drought, store famine, tiny shelves, one cheap drill, one big zone, 1-zone duel."),
      p("8.4 The loss function: what \"better\" means", H2),
      p("Parameters are judged by one loss that matches how the competition ranks teams (lower is better), computed on "
        "paired games against the current defaults:"),
      f("L = - mean( log(W / W_default) )                       growth (Kelly / log-utility)\n"
        "    + 1.0 * mean( max(0, 1 - clip(W / W_bestRival, 0.5, 2)) )   hinge: losing to the best rival\n"
        "    + 0.5 * CVaR_10%( -log(W / W_default) )             tail risk: mean of the worst 10% of games\n"
        "    + infinity if any game ends without a store          hard constraint"),
      p("Growth alone rewards average wealth; the hinge rewards rank (what the competition scores); CVaR penalises "
        "fragile settings that win on average but collapse in some games, which matters when only three rounds count. "
        "The ratio is clipped so degenerate maps cannot dominate."),
      p("8.5 Statistics gate, power and false discoveries", H2),
      f("p-value  : paired bootstrap, two-sided            power: n = ((z_0.975 + z_0.8) * sd / effect)^2\n"
        "measured sd of paired differences = 2.85%  ->  64 games per cell for a 1% effect, 16 for 2%\n"
        "Benjamini-Hochberg at FDR 10% across all cells of a test before any cell counts as significant"),
      p("About 30 comparisons were run per round; without false-discovery control several would look significant by "
        "luck. A change is adopted only if no cell is significantly worse after correction, enough cells are "
        "significantly better, and no game ends without a store."),
      p("8.6 Optimisers: separable CMA-ES with common random numbers", H2),
      p("A diagonal-covariance evolution strategy searches 15 parameters scaled to [0, 1]. Every candidate of a "
        "generation plays the same games (common random numbers), and candidates race: all play 8 games, the better "
        "half 16 more. Its best in-sample result (0.09 loss better) failed the held-out gate (better growth, worse tail): "
        "the classic winner's curse, which is why nothing is adopted without held-out validation."),
      p("8.7 Game theory: empirical game and PSRO", H2),
      p("To check robustness against strong unknown teams rather than our own test bots, the bot and 12 other strategies "
        "were played against fields of each other to build a payoff table; its Nash equilibrium was computed by "
        "fictitious play (Policy Space Response Oracles, empirical game-theoretic analysis). Result: within that pool "
        "the bot is a pure equilibrium (nothing beats a field of it). Three PSRO iterations then searched for variants "
        "that beat fields of the bot; they exist (+56%, +34%, +13%, shrinking: converging), but all of them pay with a "
        "much worse tail or a risk of ending without a store against the general field, so the gate kept the defaults."),
      p("8.8 Real-server validation", H2),
      table([["Check", "What it proves", "Result"],
             ["Fact verification", "The rules the strategy exploits hold on the real server", "all hold (e.g. refund 288 exactly)"],
             ["Replay cross-check", "Simulator = server, tick by tick", "identical in 6 games, up to 500 ticks"],
             ["Fault injection (soak)", "Survives timeouts (applied but unseen), dropped streams, restarts", "45+ games clean"],
             ["Network latency", "Last-moment bids still land with 150 +- 50 ms on every request", "1st, all bids accepted"],
             ["Full-scale game", "20 teams, 60 stores, 500 ticks", "top 2 of 20, 0 stalls, 0 rejections"]],
            [38 * mm, 80 * mm, 56 * mm]),
      p("9. Results at the competition format (500 ticks, fresh seeds)", H2),
      table([["Opponent field", "Wins (v3)", "Games without a store"],
             ["mixed", "136 / 144  (94%)", "0"], ["smart", "139 / 144  (97%)", "0"],
             ["late snipers", "138 / 144  (96%)", "0"]], [60 * mm, 60 * mm, 54 * mm]),
      p("Measured contributions: rating-aware pricing +5.9%, cancel one tick early +5.3%, long contracts +3.8%, "
        "contested-drill overbid +17% (where it applies), learning between rounds up to +17%, shortage easing up to "
        "+47% (store famine), rival-budget depletion +5.1%. Tested and rejected by the gate: portfolio penalties, budget "
        "pacing, CMA-ES and PSRO parameter sets. Known limit: the parallel auction mode is not implemented.", SM)]

SimpleDocTemplate(OUT, pagesize=A4, leftMargin=18 * mm, rightMargin=18 * mm, topMargin=16 * mm, bottomMargin=16 * mm,
                  title="SpiceRush bot v3: logic, strategy, maths and statistics").build(s, onFirstPage=footer, onLaterPages=footer)
print("written", OUT)
