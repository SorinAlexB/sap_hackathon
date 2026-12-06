// Command bot plays one game on a running SpiceRush server as one team.
//
//	go run ./cmd/bot --api-key KEY --ticks 50 [--server URL] [--agent twin|naive|baseline|economist|sniper|ratingbuilder|supplyhog|maniac|dumper|cheapskate|tierurgency]
//	                 [--dpc 1.5] [--k 3] [--tick-ms 2000] [--params file.json] [--safe] [--log run.jsonl]
//
// --ticks is the number of PLAYING ticks announced by the organisers: it is not in the API.
// The bot checks it at the start of PLAYING against the server's contract-length limit.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"spicerush/agent"
	"spicerush/agent/twinbot"
	"spicerush/agent/zoo"
	"spicerush/live"
)

func main() {
	server := flag.String("server", "http://localhost:8080", "game server base URL")
	key := flag.String("api-key", "", "team API key (required)")
	name := flag.String("agent", "twin", "twin or an opponent: naive baseline economist sniper ratingbuilder supplyhog maniac dumper cheapskate tierurgency")
	ticks := flag.Int("ticks", 0, "PLAYING ticks announced by the organisers (required)")
	dpc := flag.Float64("dpc", 1.5, "announced demandPerCustomer (the bot calibrates it)")
	k := flag.Float64("k", 3, "announced demandElasticityK (the bot calibrates it)")
	tickMs := flag.Int("tick-ms", 2000, "tick interval in ms")
	paramsFile := flag.String("params", "", "JSON file with twinbot.Params")
	safe := flag.Bool("safe", false, "closed-form fallbacks only: static price, no rival model")
	logPath := flag.String("log", "round.jsonl", "JSONL decision/request log file (\"\" = none)")
	memPath := flag.String("memory", "", "file with what earlier rounds learned: read at start, rewritten when the game ends")
	chaosTimeout := flag.Float64("chaos-timeout", 0, "soak test: probability that a request gets no usable response")
	chaosLatency := flag.Int("chaos-latency", 0, "rehearsal: extra milliseconds before every request (network latency)")
	chaosJitter := flag.Int("chaos-jitter", 0, "rehearsal: plus up to this many random milliseconds")
	chaosKill := flag.Duration("chaos-kill", 0, "soak test: mean time between forced SSE disconnects")
	seed := flag.Int64("seed", time.Now().UnixNano(), "random seed for the auction Monte Carlo")
	legacy := flag.Bool("legacy", false, "play exactly like v3.2 (every v4 change off); --params still applies on top")
	printParams := flag.Bool("print-params", false, "print the effective twin parameters as JSON and exit")
	flag.Parse()
	if *printParams {
		p := twinbot.DefaultParams()
		if *legacy {
			p = twinbot.LegacyParams()
		}
		if *paramsFile != "" {
			if b, err := os.ReadFile(*paramsFile); err == nil {
				json.Unmarshal(b, &p)
			}
		}
		b, _ := json.MarshalIndent(p, "", "  ")
		fmt.Println(string(b))
		return
	}
	if *key == "" || *ticks <= 0 {
		fmt.Fprintln(os.Stderr, "--api-key and --ticks are required")
		os.Exit(2)
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	unlock, err := lockKey(*key)
	if err != nil {
		slog.Error("another bot already runs on this API key", "err", err)
		os.Exit(1)
	}
	defer unlock()

	var logf func(kind string, f map[string]interface{})
	if *logPath != "" {
		file, err := os.Create(*logPath)
		if err != nil {
			slog.Error("cannot open log", "err", err)
			os.Exit(1)
		}
		defer file.Close()
		var mu sync.Mutex
		enc := json.NewEncoder(file)
		logf = func(kind string, f map[string]interface{}) {
			mu.Lock()
			defer mu.Unlock()
			row := map[string]interface{}{"ts": time.Now().UnixMilli(), "kind": kind}
			for a, b := range f {
				row[a] = b
			}
			enc.Encode(row)
		}
	}

	var bot agent.Agent
	switch *name {
	case "twin":
		p := twinbot.DefaultParams()
		if *legacy {
			p = twinbot.LegacyParams()
		}
		if *paramsFile != "" {
			b, err := os.ReadFile(*paramsFile)
			if err == nil {
				err = json.Unmarshal(b, &p)
			}
			if err != nil {
				slog.Error("cannot read --params", "err", err)
				os.Exit(1)
			}
		}
		p.Safe = p.Safe || *safe
		tb := twinbot.New("twin", p, *seed)
		tb.Log = logf
		if *memPath != "" {
			if m, ok := twinbot.LoadMemory(*memPath); ok {
				tb.SetMemory(m)
				slog.Info("memory loaded", "file", *memPath, "jumps", len(m.Jumps), "rho", m.Rho)
			} else {
				slog.Info("no usable memory yet", "file", *memPath)
			}
			defer func() {
				if err := tb.Memory().Save(*memPath); err != nil {
					slog.Error("cannot save memory", "err", err)
				} else {
					slog.Info("memory saved", "file", *memPath)
				}
			}()
		}
		bot = tb
	default:
		z, ok := zoo.ByName(*name, *seed)
		if !ok {
			slog.Error("unknown --agent", "agent", *name, "known", append([]string{"twin"}, zoo.Names()...))
			os.Exit(2)
		}
		bot = z
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	c := live.NewClient(*server, *key)
	if *chaosTimeout > 0 || *chaosKill > 0 || *chaosLatency > 0 || *chaosJitter > 0 {
		c.Chaos = live.NewChaos(*chaosTimeout, *chaosKill, *seed)
		c.Chaos.LatencyMs, c.Chaos.JitterMs = *chaosLatency, *chaosJitter
		slog.Warn("chaos injection enabled", "timeout", *chaosTimeout, "kill", *chaosKill)
	}
	r := live.NewRunner(c, bot, live.Options{Ticks: *ticks, DPC: *dpc, K: *k, TickMs: *tickMs, Log: logf})
	slog.Info("starting", "agent", *name, "server", *server, "ticks", *ticks)
	if err := r.Run(ctx); err != nil {
		slog.Error("run failed", "err", err)
		os.Exit(1)
	}
	slog.Info("done")
}

// lockKey takes an exclusive lock for the API key so two bots cannot share a stream.
func lockKey(key string) (func(), error) {
	sum := sha256.Sum256([]byte(key))
	path := filepath.Join(os.TempDir(), fmt.Sprintf("spicerush-%x.lock", sum[:6]))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return func() { syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}
