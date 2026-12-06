package live

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Event is one SSE event; exactly one field is set. Reconnected marks a re-established
// stream: the consumer should resynchronise from GET /game/state.
type Event struct {
	Tick        *TickEvent
	Auction     *AuctionEvent
	Market      *MarketEvent
	Contracts   *ContractsEvent
	Zone        *ZoneStatsEvent
	Reconnected bool
}

type queue struct {
	mu     sync.Mutex
	cond   *sync.Cond
	items  []Event
	closed bool
}

func newQueue() *queue {
	q := &queue{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

func (q *queue) push(e Event) {
	q.mu.Lock()
	q.items = append(q.items, e)
	q.mu.Unlock()
	q.cond.Signal()
}

func (q *queue) close() {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
	q.cond.Broadcast()
}

// Stream opens GET /stream and returns an ordered channel of events. Events are queued
// without a bound, so a slow consumer never loses an auction event. The stream reconnects
// with backoff (100 ms doubling to 2 s) and emits a Reconnected marker after each re-open.
// The channel closes when ctx is cancelled.
func (c *Client) Stream(ctx context.Context) <-chan Event {
	out := make(chan Event)
	q := newQueue()
	go func() {
		<-ctx.Done()
		q.close()
	}()
	go func() { // pump
		defer close(out)
		for {
			q.mu.Lock()
			for len(q.items) == 0 && !q.closed {
				q.cond.Wait()
			}
			if q.closed {
				q.mu.Unlock()
				return
			}
			ev := q.items[0]
			q.items = q.items[1:]
			q.mu.Unlock()
			select {
			case out <- ev:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { // reader
		backoff := 100 * time.Millisecond
		first := true
		for ctx.Err() == nil {
			got, err := c.readStream(ctx, q, first)
			if ctx.Err() != nil {
				return
			}
			first = false
			wait := backoff
			var ae *APIError
			if errors.As(err, &ae) && ae.RetryAfterMs > 0 {
				wait = time.Duration(ae.RetryAfterMs) * time.Millisecond
			}
			if got {
				backoff = 100 * time.Millisecond
				wait = backoff
			} else if backoff < 2*time.Second {
				backoff *= 2
			}
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// readStream reads one connection until it ends. got reports whether any event arrived.
func (c *Client) readStream(ctx context.Context, q *queue, first bool) (got bool, err error) {
	rctx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(rctx, "GET", c.Base+"/stream", nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("X-Api-Key", c.Key)
	req.Header.Set("Accept", "text/event-stream")
	hc := &http.Client{} // no overall timeout: the stream is long-lived
	resp, err := hc.Do(req)
	if err != nil {
		c.trace("GET", "/stream", 0, time.Now(), err)
		return false, err
	}
	defer resp.Body.Close()
	c.trace("GET", "/stream", resp.StatusCode, time.Now(), nil)
	if resp.StatusCode != http.StatusOK {
		ae := &APIError{Status: resp.StatusCode}
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if s, e := strconv.Atoi(ra); e == nil {
				ae.RetryAfterMs = int64(s) * 1000
			}
		}
		return false, ae
	}
	if !first {
		q.push(Event{Reconnected: true})
	}
	watchdog := time.AfterFunc(45*time.Second, cancel) // heartbeats arrive every 15 s
	defer watchdog.Stop()
	if d := c.Chaos.killAfter(); d > 0 {
		kill := time.AfterFunc(d, cancel) // soak test: drop the stream now and then
		defer kill.Stop()
	}
	rd := bufio.NewReaderSize(resp.Body, 1<<16)
	var name string
	var data []string
	for {
		line, err := rd.ReadString('\n')
		if err != nil {
			return got, err
		}
		watchdog.Reset(45 * time.Second)
		line = strings.TrimRight(line, "\r\n")
		switch {
		case strings.HasPrefix(line, "event:"):
			name = strings.TrimSpace(line[6:])
		case strings.HasPrefix(line, "data:"):
			data = append(data, strings.TrimSpace(line[5:]))
		case line == "":
			if name != "" {
				if ev, ok := parseEvent(name, strings.Join(data, "\n")); ok {
					q.push(ev)
					got = true
				}
			}
			name, data = "", nil
		}
	}
}

func parseEvent(name, data string) (Event, bool) {
	var ev Event
	var err error
	switch name {
	case "tick":
		var e TickEvent
		err, ev.Tick = json.Unmarshal([]byte(data), &e), &e
	case "auction":
		var e AuctionEvent
		err, ev.Auction = json.Unmarshal([]byte(data), &e), &e
	case "market":
		var e MarketEvent
		err, ev.Market = json.Unmarshal([]byte(data), &e), &e
	case "contracts":
		var e ContractsEvent
		err, ev.Contracts = json.Unmarshal([]byte(data), &e), &e
	case "zone-stats":
		var e ZoneStatsEvent
		err, ev.Zone = json.Unmarshal([]byte(data), &e), &e
	default:
		return ev, false // heartbeat and unknown events
	}
	if err != nil {
		return ev, false
	}
	return ev, true
}

var _ = fmt.Sprintf
