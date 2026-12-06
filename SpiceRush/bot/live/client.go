package live

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// APIError is an HTTP error response from the server.
type APIError struct {
	Status       int
	Code         string
	Message      string
	RetryAfterMs int64
}

func (e *APIError) Error() string {
	return fmt.Sprintf("HTTP %d %s %s", e.Status, e.Code, e.Message)
}

// IsNoResponse reports whether err means the request may or may not have reached the server
// (timeout, connection reset): the outcome of a write is unknown.
func IsNoResponse(err error) bool {
	if err == nil {
		return false
	}
	var ae *APIError
	return !errors.As(err, &ae)
}

// Client is the REST client. Every write sends JSON integers only.
type Client struct {
	Base    string
	Key     string
	HTTP    *http.Client
	Timeout time.Duration
	// Trace is called after every request (for the JSONL log). May be nil.
	Trace func(method, path string, status int, took time.Duration, err error)
	// Chaos injects faults in soak tests. May be nil.
	Chaos *Chaos
}

// NewClient returns a client with a 1.5 s per-request timeout.
func NewClient(base, key string) *Client {
	return &Client{Base: strings.TrimRight(base, "/"), Key: key, HTTP: &http.Client{}, Timeout: 1500 * time.Millisecond}
}

func (c *Client) do(ctx context.Context, method, path string, body, out interface{}, retry429 bool) error {
	for attempt := 0; ; attempt++ {
		err := c.once(ctx, method, path, body, out)
		var ae *APIError
		if retry429 && attempt == 0 && errors.As(err, &ae) && ae.Status == http.StatusTooManyRequests {
			wait := time.Duration(ae.RetryAfterMs) * time.Millisecond
			if wait <= 0 || wait > 2*time.Second {
				wait = 500 * time.Millisecond
			}
			select {
			case <-time.After(wait):
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return err
	}
}

func (c *Client) once(ctx context.Context, method, path string, body, out interface{}) error {
	start := time.Now()
	if d := c.Chaos.delay(); d > 0 {
		select { // simulated one-way latency: the request leaves this much later
		case <-time.After(d):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	fail, after := c.Chaos.decide()
	if fail && !after {
		c.trace(method, path, 0, start, errInjected)
		return errInjected // dropped before it was sent
	}
	err := c.send(ctx, method, path, body, out, start)
	if fail && after {
		c.trace(method, path, 0, start, errInjected)
		return errInjected // the server answered, the client never saw it
	}
	return err
}

func (c *Client) send(ctx context.Context, method, path string, body, out interface{}, start time.Time) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	rctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(rctx, method, c.Base+path, rdr)
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", c.Key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		c.trace(method, path, 0, start, err)
		return err
	}
	defer resp.Body.Close()
	raw, rerr := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		ae := &APIError{Status: resp.StatusCode}
		var eb struct {
			Error        string `json:"error"`
			Code         string `json:"code"`
			RetryAfterMs int64  `json:"retryAfterMs"`
		}
		if json.Unmarshal(raw, &eb) == nil {
			ae.Code, ae.Message, ae.RetryAfterMs = eb.Code, eb.Error, eb.RetryAfterMs
		} else {
			ae.Message = strings.TrimSpace(string(raw))
		}
		if ra := resp.Header.Get("Retry-After"); ra != "" && ae.RetryAfterMs == 0 {
			if s, err := strconv.Atoi(ra); err == nil {
				ae.RetryAfterMs = int64(s) * 1000
			}
		}
		c.trace(method, path, resp.StatusCode, start, ae)
		return ae
	}
	if rerr != nil {
		c.trace(method, path, resp.StatusCode, start, rerr)
		return rerr
	}
	c.trace(method, path, resp.StatusCode, start, nil)
	if out != nil && len(bytes.TrimSpace(raw)) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

func (c *Client) trace(method, path string, status int, start time.Time, err error) {
	if c.Trace != nil {
		c.Trace(method, path, status, time.Since(start), err)
	}
}

func (c *Client) Me(ctx context.Context) (Me, error) {
	var m Me
	return m, c.do(ctx, "GET", "/teams/me", nil, &m, true)
}

func (c *Client) GameState(ctx context.Context) (GameState, error) {
	var s GameState
	return s, c.do(ctx, "GET", "/game/state", nil, &s, true)
}

func (c *Client) Store(ctx context.Context, id int64) (StoreDetail, error) {
	var s StoreDetail
	return s, c.do(ctx, "GET", fmt.Sprintf("/stores/%d", id), nil, &s, true)
}

func (c *Client) Suppliers(ctx context.Context) ([]Supplier, error) {
	var s []Supplier
	return s, c.do(ctx, "GET", "/suppliers", nil, &s, true)
}

func (c *Client) Leaderboard(ctx context.Context) ([]LBEntry, error) {
	var s []LBEntry
	return s, c.do(ctx, "GET", "/leaderboard", nil, &s, true)
}

// Bid places one auction bid. It is never retried: a cooldown 429 means the moment passed.
func (c *Client) Bid(ctx context.Context, roundID, amount int64) error {
	return c.do(ctx, "POST", "/auction/bid", map[string]int64{"roundId": roundID, "amount": amount}, nil, false)
}

// SubmitContract signs a contract. A transport error leaves the outcome unknown (see IsNoResponse).
func (c *Client) SubmitContract(ctx context.Context, r ContractRequest) error {
	return c.do(ctx, "POST", "/contracts", r, nil, true)
}

func (c *Client) CancelContract(ctx context.Context, id int64) error {
	return c.do(ctx, "DELETE", fmt.Sprintf("/contracts/%d", id), nil, nil, true)
}

func (c *Client) SetPrice(ctx context.Context, storeID, price int64) error {
	body := map[string]interface{}{"productCategory": "PRODUCE", "qualityTier": "STANDARD", "price": price}
	return c.do(ctx, "PUT", fmt.Sprintf("/stores/%d/pricing", storeID), body, nil, true)
}
