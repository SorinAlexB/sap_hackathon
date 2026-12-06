package live

import (
	"context"
	"math/rand"
	"sync"
	"time"
)

// Chaos injects faults for soak tests (cmd/bot --chaos-timeout / --chaos-kill). Half of the
// injected request failures happen before the request is sent and half after the server has
// answered, which is the dangerous case for writes: applied, but the client sees a timeout.
type Chaos struct {
	TimeoutProb float64       // probability that a request gets no usable response
	StreamKill  time.Duration // mean time between forced SSE disconnects (0 = never)
	Active      bool          // set once the bootstrap is done, so the bot can start
	LatencyMs   int           // extra delay before every request (simulated network latency)
	JitterMs    int           // plus a uniform random delay up to this

	mu  sync.Mutex
	rng *rand.Rand
}

// NewChaos returns a fault injector with a fixed seed.
func NewChaos(timeoutProb float64, streamKill time.Duration, seed int64) *Chaos {
	return &Chaos{TimeoutProb: timeoutProb, StreamKill: streamKill, rng: rand.New(rand.NewSource(seed))}
}

// decide reports whether this request fails and, if so, whether it fails after the server
// has already answered.
func (c *Chaos) decide() (fail, after bool) {
	if c == nil || !c.Active || c.TimeoutProb <= 0 {
		return false, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rng.Float64() < c.TimeoutProb, c.rng.Intn(2) == 1
}

// delay is the simulated network latency for one request (0 when not configured).
func (c *Chaos) delay() time.Duration {
	if c == nil || c.LatencyMs <= 0 && c.JitterMs <= 0 {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	d := c.LatencyMs
	if c.JitterMs > 0 {
		d += c.rng.Intn(c.JitterMs + 1)
	}
	return time.Duration(d) * time.Millisecond
}

// killAfter returns how long to let a new stream live, or 0 for no forced drop.
func (c *Chaos) killAfter() time.Duration {
	if c == nil || c.StreamKill <= 0 { // the stream opens before Active is set, so it is not checked here
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Duration((0.5 + c.rng.Float64()) * float64(c.StreamKill))
}

var errInjected = context.DeadlineExceeded
