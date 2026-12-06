package live

import (
	"sort"
	"sync"
	"time"
)

// Clock estimates the server clock and the request latency.
//
// Auction events carry an absolute deadline in server time. The first sight of a round is
// at most one poll interval (250 ms) plus latency after it opened, so the minimum over
// rounds of (local receive time - (deadline - round length)) converges to the clock offset.
// The estimate is then moved half an RTT later, which errs toward bidding early.
type Clock struct {
	mu       sync.Mutex
	Now      func() time.Time
	Margin   time.Duration // safety added to the p99 RTT
	rtts     []time.Duration
	deltaMin time.Duration // local - server, upper bound
	rounds   int
}

// NewClock returns a clock using the wall clock and a 150 ms margin.
func NewClock() *Clock {
	return &Clock{Now: time.Now, Margin: 150 * time.Millisecond, deltaMin: 1<<62 - 1}
}

// ObserveRTT records one request round trip.
func (k *Clock) ObserveRTT(d time.Duration) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.rtts = append(k.rtts, d)
	if len(k.rtts) > 64 {
		k.rtts = k.rtts[1:]
	}
}

// ObserveRound records the first sight of an OPEN round.
func (k *Clock) ObserveRound(endsAtEpochMs int64, roundSeconds int, recv time.Time) {
	k.mu.Lock()
	defer k.mu.Unlock()
	opened := time.UnixMilli(endsAtEpochMs - int64(roundSeconds)*1000)
	delta := recv.Sub(opened)
	k.rounds++
	if delta < k.deltaMin {
		k.deltaMin = delta
	}
}

func (k *Clock) percentile(p float64) time.Duration {
	if len(k.rtts) == 0 {
		return 100 * time.Millisecond
	}
	s := append([]time.Duration(nil), k.rtts...)
	sort.Slice(s, func(a, b int) bool { return s[a] < s[b] })
	i := int(p * float64(len(s)-1))
	return s[i]
}

// ServerNowMs is the estimated server time in epoch milliseconds.
func (k *Clock) ServerNowMs() int64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.serverNow(k.Now())
}

func (k *Clock) serverNow(local time.Time) int64 {
	if k.rounds == 0 {
		return local.UnixMilli()
	}
	return local.Add(-k.deltaMin).Add(k.percentile(0.5) / 2).UnixMilli()
}

// SafeMs is how long before a deadline a request must be sent: p99 RTT plus a margin, plus
// a poll interval of allowance until a few rounds have tightened the clock estimate.
func (k *Clock) SafeMs() int {
	k.mu.Lock()
	defer k.mu.Unlock()
	d := k.percentile(0.99) + k.Margin
	if k.rounds < 3 {
		d += 250 * time.Millisecond
	}
	return int(d / time.Millisecond)
}

// SafeSendTime is the local time at which a bid for a round with the given server deadline
// should be sent.
func (k *Clock) SafeSendTime(deadlineEpochMs int64) time.Time {
	k.mu.Lock()
	defer k.mu.Unlock()
	d := k.percentile(0.99) + k.Margin
	if k.rounds < 3 {
		d += 250 * time.Millisecond
	}
	localDeadline := time.UnixMilli(deadlineEpochMs).Add(k.deltaMin).Add(-k.percentile(0.5) / 2)
	if k.rounds == 0 {
		localDeadline = time.UnixMilli(deadlineEpochMs)
	}
	return localDeadline.Add(-d)
}

// LocalTime converts a server epoch time (ms) to local time using the current estimate.
func (k *Clock) LocalTime(serverMs int64) time.Time {
	k.mu.Lock()
	defer k.mu.Unlock()
	t := time.UnixMilli(serverMs)
	if k.rounds == 0 {
		return t
	}
	return t.Add(k.deltaMin).Add(-k.percentile(0.5) / 2)
}
