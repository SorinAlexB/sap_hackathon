package live

import (
	"context"
	"sync"

	"spicerush/agent"
)

// Req is one PLAYING-phase request in server ids.
type Req struct {
	Kind       int // agent.SetPrice | agent.Submit | agent.Cancel
	StoreID    int64
	SupplierID int64
	Qty, Dur   int
	Price      int64 // selling price (SetPrice) or offered price (Submit)
	ContractID int64

	registered bool // already recorded as pending by Register
}

// Result is the outcome of one Req.
type Result struct {
	Req     Req
	Status  int    // HTTP status, 0 = no response
	Code    string // server error code
	Msg     string
	Unknown bool // a write got no response: it may have been applied
}

// OK reports a 2xx response.
func (r Result) OK() bool { return r.Status >= 200 && r.Status < 300 }

type pendingSubmit struct {
	StoreID, SupplierID int64
	Qty, Dur            int
	Offer               int64
	Tick                int // tick at which the request was sent
}

// Executor sends actions and keeps every submit "pending" until a contracts event shows it,
// so the next plan cannot order the same supply twice (a timed-out request may have succeeded,
// and a successful one only appears in the next contracts event).
type Executor struct {
	C    *Client
	Log  func(kind string, f map[string]interface{})
	mu   sync.Mutex
	pend []pendingSubmit
	gone map[int64]bool // cancelled contract ids
}

// NewExecutor returns an executor.
func NewExecutor(c *Client) *Executor { return &Executor{C: c, gone: map[int64]bool{}} }

// Register records the submits in reqs as pending right away, before they are sent. Call it on
// the goroutine that plans: if ticks arrive in a burst (a server catching up after a pause), the
// next plan must already see these orders, or it would place them a second time.
func (e *Executor) Register(tick int, reqs []Req) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := range reqs {
		r := &reqs[i]
		if r.Kind == agent.Submit && !r.registered {
			e.pend = append(e.pend, pendingSubmit{r.StoreID, r.SupplierID, r.Qty, r.Dur, r.Price, tick})
			r.registered = true
		}
	}
}

// Do sends cancels first (their refund funds the new orders), then everything else in parallel.
func (e *Executor) Do(ctx context.Context, tick int, reqs []Req) []Result {
	var cancels, rest []Req
	for _, r := range reqs {
		if r.Kind == agent.Cancel {
			if r.ContractID > 0 { // synthetic pending contracts have no server id yet
				cancels = append(cancels, r)
			}
		} else {
			rest = append(rest, r)
		}
	}
	res := e.parallel(ctx, tick, cancels)
	return append(res, e.parallel(ctx, tick, rest)...)
}

func (e *Executor) parallel(ctx context.Context, tick int, reqs []Req) []Result {
	out := make([]Result, len(reqs))
	var wg sync.WaitGroup
	for i, r := range reqs {
		wg.Add(1)
		go func(i int, r Req) {
			defer wg.Done()
			out[i] = e.one(ctx, tick, r)
		}(i, r)
	}
	wg.Wait()
	return out
}

func (e *Executor) one(ctx context.Context, tick int, r Req) Result {
	var err error
	switch r.Kind {
	case agent.SetPrice:
		err = e.C.SetPrice(ctx, r.StoreID, r.Price)
	case agent.Cancel:
		err = e.C.CancelContract(ctx, r.ContractID)
	case agent.Submit:
		if !r.registered {
			e.Register(tick, []Req{r})
		}
		idx := 0
		err = e.C.SubmitContract(ctx, ContractRequest{SupplierID: r.SupplierID, StoreID: r.StoreID,
			QuantityPerTick: r.Qty, OfferedPrice: r.Price, DurationTicks: r.Dur})
		if err != nil && !IsNoResponse(err) {
			e.drop(idx, r, tick) // a clean rejection: nothing was created
		}
	}
	res := Result{Req: r}
	if err == nil {
		res.Status = 200
		if r.Kind == agent.Cancel {
			e.mu.Lock()
			e.gone[r.ContractID] = true
			e.mu.Unlock()
		}
	} else if ae, ok := err.(*APIError); ok {
		res.Status, res.Code, res.Msg = ae.Status, ae.Code, ae.Message
	} else {
		res.Unknown = true
		res.Msg = err.Error()
	}
	if e.Log != nil {
		e.Log("action", map[string]interface{}{"tick": tick, "act": r.Kind, "store": r.StoreID, "supplier": r.SupplierID,
			"qty": r.Qty, "dur": r.Dur, "price": r.Price, "contract": r.ContractID, "status": res.Status,
			"code": res.Code, "msg": res.Msg, "unknown": res.Unknown})
	}
	return res
}

func (e *Executor) drop(_ int, r Req, tick int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i, p := range e.pend {
		if p.StoreID == r.StoreID && p.SupplierID == r.SupplierID && p.Qty == r.Qty && p.Offer == r.Price && p.Dur == r.Dur && p.Tick == tick {
			e.pend = append(e.pend[:i], e.pend[i+1:]...)
			return
		}
	}
}

// Reconcile removes pending submits that now appear in the contracts event and those older
// than three ticks (assumed lost). It returns what is still pending.
func (e *Executor) Reconcile(cs []ContractState, tick int) []pendingSubmit {
	e.mu.Lock()
	defer e.mu.Unlock()
	used := make([]bool, len(cs))
	var keep []pendingSubmit
	for _, p := range e.pend {
		matched := false
		for i, c := range cs {
			if used[i] || c.StoreID != p.StoreID || c.SupplierID != p.SupplierID || c.QuantityPerTick != p.Qty ||
				c.OfferedPrice != p.Offer || c.DurationTicks != p.Dur || int(c.EndTick)-c.DurationTicks < p.Tick {
				continue
			}
			used[i], matched = true, true
			break
		}
		if !matched && tick-p.Tick < 3 {
			keep = append(keep, p)
		}
	}
	e.pend = keep
	return append([]pendingSubmit(nil), keep...)
}

// Pending returns the submits not yet confirmed by a contracts event.
func (e *Executor) Pending() []pendingSubmit {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]pendingSubmit(nil), e.pend...)
}

// Cancelled reports whether we already cancelled a contract.
func (e *Executor) Cancelled(id int64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.gone[id]
}
