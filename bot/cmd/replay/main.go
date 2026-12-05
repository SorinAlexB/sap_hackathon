// Command replay replays a real game, recorded in the bots' JSONL logs, through the twin and
// compares every tick: team cash, store ratings and our stock must match the server exactly.
//
//	go run ./cmd/replay --logs DIR        (DIR holds one .jsonl per bot, written by cmd/bot --log)
//
// All teams of the game must be Go bots started with --log, because rival actions are needed.
// Exit 0 and "CROSSCHECK PASS" only when nothing differs.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"

	"spicerush/twin"
)

type row map[string]interface{}

func num(r row, k string) float64 { f, _ := r[k].(float64); return f }
func str(r row, k string) string  { s, _ := r[k].(string); return s }
func ints(v interface{}) []int {
	var out []int
	for _, x := range v.([]interface{}) {
		out = append(out, int(x.(float64)))
	}
	return out
}

type botLog struct {
	file     string
	me       int
	rows     []row
	states   map[int]row
	idToTick map[int]row // server contract id -> contract attributes (from state rows)
}

func readLog(path string) (*botLog, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b := &botLog{file: path, states: map[int]row{}, idToTick: map[int]row{}}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		var r row
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			continue
		}
		b.rows = append(b.rows, r)
		switch str(r, "kind") {
		case "lobby": // the last one wins (the world is re-read when the auction starts)
			b.me = int(num(r, "me"))
		case "state":
			b.states[int(num(r, "tick"))] = r
			if cs, ok := r["contracts"].([]interface{}); ok {
				for _, c := range cs {
					cr := row(c.(map[string]interface{}))
					b.idToTick[int(num(cr, "id"))] = cr
				}
			}
		}
	}
	return b, sc.Err()
}

func main() {
	dir := flag.String("logs", "", "directory with the bots' .jsonl logs")
	flag.Parse()
	files, _ := filepath.Glob(filepath.Join(*dir, "*.jsonl"))
	if len(files) == 0 {
		fmt.Println("no logs found in", *dir)
		os.Exit(2)
	}
	var logs []*botLog
	for _, f := range files {
		l, err := readLog(f)
		if err != nil {
			fmt.Println(err)
			os.Exit(2)
		}
		logs = append(logs, l)
	}
	var lobby row
	for _, r := range logs[0].rows { // the last lobby row describes the game actually played
		if str(r, "kind") == "lobby" {
			lobby = r
		}
	}
	p := twin.DefaultParams()
	pj, _ := json.Marshal(lobby["params"])
	json.Unmarshal(pj, &p)
	// the twin's Params field names are exported Go names, so the log's JSON round-trips
	nTeams := int(num(lobby, "teams"))
	shelf := ints(lobby["shelf"])
	stores := make([]twin.Store, len(shelf))
	for i := range stores {
		stores[i] = twin.Store{ID: i, Shelf: shelf[i], Owner: -1}
	}
	var zones []twin.Zone
	for i, z := range lobby["zoneInfo"].([]interface{}) {
		zm := z.(map[string]interface{})
		zones = append(zones, twin.Zone{ID: i, Pop: int(zm["Pop"].(float64)), Stores: ints(zm["Stores"])})
	}
	var sups []twin.Supplier
	for i, s := range lobby["supInfo"].([]interface{}) {
		sm := s.(map[string]interface{})
		sups = append(sups, twin.Supplier{ID: i, Price: int64(sm["price"].(float64)), Cap: int(sm["cap"].(float64))})
	}
	w := twin.NewWorld(p, stores, zones, sups, nTeams)
	storeIDs, supIDs := ints(lobby["storeIDs"]), ints(lobby["supIDs"])
	storeIdx, supIdx := map[int]int{}, map[int]int{}
	for i, id := range storeIDs {
		storeIdx[id] = i
	}
	for i, id := range supIDs {
		supIdx[id] = i
	}
	// auction outcome (every bot logs the same closed rounds)
	for _, r := range logs[0].rows {
		if str(r, "kind") == "closed" && num(r, "winner") >= 0 {
			i, t := int(num(r, "idx")), int(num(r, "winner"))
			w.Stores[i].Owner = t
			w.Cash[t] -= int64(num(r, "price"))
		}
	}
	type act struct {
		ts   float64
		team int
		r    row
	}
	byTick := map[int][]act{}
	for _, l := range logs {
		for _, r := range l.rows {
			if str(r, "kind") != "action" || num(r, "status") != 200 {
				continue
			}
			t := int(num(r, "tick"))
			byTick[t] = append(byTick[t], act{num(r, "ts"), l.me, r})
		}
	}
	for _, a := range byTick {
		sort.SliceStable(a, func(i, j int) bool { return a[i].ts < a[j].ts })
	}
	finalTick := p.PlayingTicks
	fail := func(tick int, what string, want, got interface{}) {
		fmt.Printf("CROSSCHECK FAIL at tick %d: %s: server %v, twin %v\n", tick, what, want, got)
		os.Exit(1)
	}
	apply := func(tick int) {
		for _, a := range byTick[tick] {
			r := a.r
			store := -1
			if id := int(num(r, "store")); id != 0 {
				store = storeIdx[id]
			}
			switch int(num(r, "act")) {
			case 0: // SetPrice
				w.SetPrice(a.team, store, int64(num(r, "price")))
			case 1: // Submit
				w.Submit(a.team, supIdx[int(num(r, "supplier"))], store, int(num(r, "qty")), int64(num(r, "price")), int(num(r, "dur")))
			case 2: // Cancel: find the twin contract with the same attributes as the server's
				var attrs row
				for _, l := range logs {
					if l.me == a.team {
						attrs = l.idToTick[int(num(r, "contract"))]
					}
				}
				if attrs == nil {
					fail(tick, "cancel of an unknown contract", num(r, "contract"), nil)
				}
				done := false
				for _, c := range w.LiveContracts(a.team) {
					if c.Store == int(num(attrs, "store")) && c.Supplier == int(num(attrs, "sup")) && c.Qty == int(num(attrs, "qty")) &&
						c.Offer == int64(num(attrs, "offer")) && c.Dur == int(num(attrs, "dur")) && c.End == int(num(attrs, "end")) {
						w.Cancel(a.team, c.ID)
						done = true
						break
					}
				}
				if !done {
					fail(tick, "no twin contract matches the cancelled server contract", attrs, nil)
				}
			}
		}
	}
	apply(0)
	checked := 0
	for tick := 1; tick <= finalTick; tick++ {
		w.Step()
		ref := logs[0].states[tick]
		if tick < finalTick && ref == nil {
			continue // a tick whose events were missed
		}
		if ref != nil {
			cash := ref["cash"].([]interface{})
			for t := 0; t < nTeams; t++ {
				if int64(cash[t].(float64)) != w.Cash[t] {
					fail(tick, fmt.Sprintf("cash of team %d", t), int64(cash[t].(float64)), w.Cash[t])
				}
			}
			rating := ref["rating"].([]interface{})
			for i := range w.Stores {
				if w.Stores[i].Owner >= 0 && math.Abs(rating[i].(float64)-w.Stores[i].Rating) > 1e-9 {
					fail(tick, fmt.Sprintf("rating of store %d", i), rating[i], w.Stores[i].Rating)
				}
			}
			for _, l := range logs {
				st := l.states[tick]
				if st == nil {
					continue
				}
				for k, v := range st["stock"].(map[string]interface{}) {
					var i int
					fmt.Sscan(k, &i)
					if int(v.(float64)) != w.Stores[i].Stock {
						fail(tick, fmt.Sprintf("stock of store %d (team %d)", i, l.me), int(v.(float64)), w.Stores[i].Stock)
					}
				}
			}
			checked++
		}
		apply(tick)
	}
	for _, l := range logs {
		for _, r := range l.rows {
			if str(r, "kind") == "finished" {
				if want, got := int64(num(r, "score")), w.Score(l.me); want != got {
					fail(finalTick, fmt.Sprintf("final score of team %d", l.me), want, got)
				}
			}
		}
	}
	fmt.Printf("CROSSCHECK PASS: %d ticks, %d teams, cash, ratings, stock and final scores identical\n", checked, nTeams)
}
