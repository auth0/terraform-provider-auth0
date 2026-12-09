// Package ratelimit spaces out Management API requests so the provider stays
// inside the tenant's rate limits, instead of hitting them and retrying.
//
// One Transport serves a whole provider configuration: every Terraform worker
// and both SDK clients go through it. A request is sent only when all of these
// allow it:
//   - the token bucket: one turn every 1/RequestsPerSecond, and up to Burst-1
//     turns (at least 1) available at once after a quiet spell;
//   - the per-second cap: at most Burst-1 sends in any second, but never fewer
//     than the rate needs;
//   - the server's bucket, as its headers describe it: not paused by a 429, and
//     with per-minute budget left after the requests already in flight.
//
// The check happens at send time, unused turns are given back, and a request
// that would wait longer than MaxWait fails with a clear error.
package ratelimit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultMaxWait is the longest one request waits, across all its retries.
	DefaultMaxWait = 10 * time.Minute

	// Widens the one-second window a little, so the cap still holds on actual
	// send times when timers fire late.
	burstWindowGuard = 10 * time.Millisecond

	// Shortest pause after a 429, so a stale reset time can't cause an instant resend.
	minPause = 250 * time.Millisecond

	// A reset further ahead than this can't be real (milliseconds sent instead
	// of seconds, say), so it's ignored and Retry-After is used instead.
	maxResetAhead = 2 * time.Minute

	// Longest pause taken from Retry-After. A reset time needs no cap of its own:
	// it's ignored when more than maxResetAhead away.
	maxRetryAfter = time.Minute

	// Spreads paused requests out, so they don't all resend at the same moment.
	maxJitter = 300 * time.Millisecond

	// Auth0's clock may lag ours, so a spent minute stays spent until this long
	// after its reset time.
	resetSkew = 500 * time.Millisecond
)

// Limits on the settings: well above the highest published plan, and far from
// overflowing the time arithmetic.
const (
	MinRequestsPerSecond = 0.01
	MaxRequestsPerSecond = 100000
	MaxBurst             = 100000
)

// Config holds the pacing settings. Pacing is off when RequestsPerSecond is 0.
type Config struct {
	// RequestsPerSecond is the tenant's sustained rate (the docs' "sustained" limit).
	RequestsPerSecond float64
	// Burst is the tenant's burst size (the docs' "burst" limit).
	// Zero means "same as the rate, rounded up".
	Burst int
	// MaxWait bounds how long one request may wait. Zero means DefaultMaxWait.
	MaxWait time.Duration
}

// Enabled reports whether pacing is configured.
func (c Config) Enabled() bool {
	return c.RequestsPerSecond > 0
}

// Normalized returns the config with defaults filled in.
func (c Config) Normalized() Config {
	if c.Burst <= 0 {
		c.Burst = int(c.RequestsPerSecond)
		if float64(c.Burst) < c.RequestsPerSecond {
			c.Burst++
		}
		if c.Burst < 1 {
			c.Burst = 1
		}
	}
	if c.MaxWait <= 0 {
		c.MaxWait = DefaultMaxWait
	}
	return c
}

// MaxWaitError is returned when a request would wait longer than Config.MaxWait.
type MaxWaitError struct {
	Method            string
	Path              string
	MaxWait           time.Duration
	RequestsPerSecond float64
	// Queued is true when the request was waiting for its own turn, and false
	// when the tenant's limit stayed used up (a 429 pause, or a spent minute).
	Queued bool
}

func (e *MaxWaitError) Error() string {
	if e.Queued {
		return fmt.Sprintf(
			"%s %s: would wait longer than rate_limit.max_wait (%s) for its turn at "+
				"rate_limit.requests_per_second (%g). Raise max_wait, or raise requests_per_second "+
				"if the tenant's plan allows it.",
			e.Method, e.Path, e.MaxWait, e.RequestsPerSecond,
		)
	}
	return fmt.Sprintf(
		"%s %s: the tenant's Auth0 Management API rate limit for this request stayed used up for longer than "+
			"rate_limit.max_wait (%s). Other traffic may be using the tenant's budget, or "+
			"rate_limit.requests_per_second (%g) may be higher than the tenant allows. Check the limits for your plan: "+
			"https://auth0.com/docs/troubleshoot/customer-support/operational-policies/rate-limit-policy",
		e.Method, e.Path, e.MaxWait, e.RequestsPerSecond,
	)
}

// tokenBucket is a token bucket stored as a schedule (GCRA), not a counter. The
// tat field is when the bucket would be full again, interval is the time per
// turn, and tau sets how many turns can go at once: tau/interval + 1.
type tokenBucket struct {
	interval time.Duration
	tau      time.Duration
	tat      time.Time
}

func (b *tokenBucket) earliest(t time.Time) time.Time {
	if e := b.tat.Add(-b.tau); e.After(t) {
		return e
	}
	return t
}

func (b *tokenBucket) reserve(t time.Time) {
	if b.tat.Before(t) {
		b.tat = t
	}
	b.tat = b.tat.Add(b.interval)
}

// refund gives back one unused turn.
func (b *tokenBucket) refund() {
	b.tat = b.tat.Add(-b.interval)
}

// drain empties the saved turns: the next turn is one interval away.
func (b *tokenBucket) drain(now time.Time) {
	if empty := now.Add(b.tau + b.interval); b.tat.Before(empty) {
		b.tat = empty
	}
}

// window caps sends at limit per span.
type window struct {
	limit int
	span  time.Duration
	times []time.Time // Booked send times, non-decreasing.
}

func (w *window) earliest(t time.Time) time.Time {
	if n := len(w.times); n > 0 && w.times[n-1].After(t) {
		t = w.times[n-1]
	}
	if n := len(w.times); n >= w.limit {
		if c := w.times[n-w.limit].Add(w.span); c.After(t) {
			t = c
		}
	}
	return t
}

// reserve books a send at t. It forgets only sends older than a span before
// now: a booking at t may be given back, and the sends before it must still count.
func (w *window) reserve(t, now time.Time) {
	w.times = append(w.times, t)
	cut := 0
	for cut < len(w.times) && now.Sub(w.times[cut]) >= w.span {
		cut++
	}
	w.times = w.times[cut:]
}

// refund removes the booking at t, for a turn that won't be sent.
func (w *window) refund(t time.Time) {
	for i := len(w.times) - 1; i >= 0; i-- {
		if w.times[i].Equal(t) {
			w.times = append(w.times[:i], w.times[i+1:]...)
			return
		}
	}
}

// bucket tracks one server-side rate-limit bucket, as seen in response headers.
type bucket struct {
	pausedUntil time.Time     // Set by a 429.
	windowReset time.Time     // End of the current per-minute window.
	remaining   int           // Lowest Remaining seen in that window.
	inflight    int           // Requests booked or sent, not yet answered.
	paused      chan struct{} // Closed when the bucket pauses, to wake its waiters.
}

// pausedSignal returns a channel that is closed the next time the bucket pauses.
func (b *bucket) pausedSignal() <-chan struct{} {
	if b.paused == nil {
		b.paused = make(chan struct{})
	}
	return b.paused
}

// wakeWaiters wakes every request waiting for a turn on this bucket, so the
// ones that can't go yet give their turns back to the rest.
func (b *bucket) wakeWaiters() {
	if b.paused != nil {
		close(b.paused)
		b.paused = nil
	}
}

// windowEnd is when the per-minute window can be trusted to have reset.
func (b *bucket) windowEnd() time.Time {
	return b.windowReset.Add(resetSkew)
}

// windowSpent reports whether the minute's budget is used up, counting the
// requests already in flight.
func (b *bucket) windowSpent(now time.Time) bool {
	return b.windowEnd().After(now) && b.remaining-b.inflight <= 0
}

// turn is one booked send: its time, whether it still holds a slot in the token
// bucket and window, and which bucket counts it as in flight.
type turn struct {
	at      time.Time
	held    bool
	counted *bucket
}

// Transport is an http.RoundTripper that paces requests. Create it with New.
type Transport struct {
	next    http.RoundTripper
	cfg     Config
	now     func() time.Time
	sleep   func(ctx context.Context, d time.Duration, wake <-chan struct{}) error
	jitter  func() time.Duration
	mu      sync.Mutex
	tokens  tokenBucket
	burst   window
	segKey  map[string]string // First path segment -> bucket key.
	buckets map[string]*bucket
}

// New returns a pacing transport in front of next.
func New(next http.RoundTripper, cfg Config) *Transport {
	cfg = cfg.Normalized()
	interval := time.Duration(float64(time.Second) / cfg.RequestsPerSecond)

	// Keep one turn in hand, below the server's bucket, so a request delayed by
	// the network never arrives before the server has room for it.
	saved := cfg.Burst - 1
	if saved < 1 {
		saved = 1
	}
	tau := time.Duration(saved-1) * interval

	// The same spare turn per second, unless that would hold us below the rate.
	perSecond := cfg.Burst - 1
	if minimum := int(math.Ceil(cfg.RequestsPerSecond)); perSecond < minimum {
		perSecond = minimum
	}

	t := &Transport{
		next:    next,
		cfg:     cfg,
		now:     time.Now,
		sleep:   sleepContext,
		jitter:  func() time.Duration { return time.Duration(rand.Int63n(int64(maxJitter))) }, // #nosec G404 -- jitter only.
		burst:   window{limit: perSecond, span: time.Second + burstWindowGuard},
		segKey:  map[string]string{},
		buckets: map[string]*bucket{},
	}
	// Start with one turn, not a full burst: the last Terraform command, or
	// someone else, may have just emptied the tenant's bucket.
	t.tokens = tokenBucket{interval: interval, tau: tau, tat: t.now().Add(tau)}
	return t
}

// errWoken means a wait was cut short because the request's bucket paused.
var errWoken = errors.New("bucket paused")

// sleepContext waits for d, or until ctx is done, or until wake is closed.
func sleepContext(ctx context.Context, d time.Duration, wake <-chan struct{}) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-wake:
		return errWoken
	}
}

// RoundTrip implements http.RoundTripper.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := ensureReplayableBody(req); err != nil {
		return nil, err
	}

	seg := pathSegment(req)
	deadline := t.now().Add(t.cfg.MaxWait)

	for attempt := 0; ; attempt++ {
		turn, err := t.waitTurn(req, seg, deadline)
		if err != nil {
			closeBody(req)
			return nil, err
		}

		if attempt > 0 && req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				t.release(turn)
				return nil, err
			}
			req.Body = body
		}

		resp, err := t.next.RoundTrip(req)
		if err != nil {
			t.uncount(turn)
			return nil, err
		}
		t.observe(seg, turn, resp)
		if resp.StatusCode != http.StatusTooManyRequests {
			return resp, nil
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		_ = resp.Body.Close()
		if !t.now().Before(deadline) {
			return nil, t.maxWaitError(req, false)
		}
	}
}

// ensureReplayableBody buffers a body that can't be re-read, so a retry after a
// 429 sends the same body, not an empty one.
func ensureReplayableBody(req *http.Request) error {
	if req.Body == nil || req.Body == http.NoBody || req.GetBody != nil {
		return nil
	}
	data, err := io.ReadAll(req.Body)
	_ = req.Body.Close()
	if err != nil {
		return err
	}
	req.Body = io.NopCloser(bytes.NewReader(data))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(data)), nil
	}
	return nil
}

func closeBody(req *http.Request) {
	if req.Body != nil {
		_ = req.Body.Close()
	}
}

// waitTurn waits until the request may go, and returns its turn.
//
// If the request's bucket is closed, it waits without holding a turn, so it
// never slows down other buckets. It books a turn only if the turn comes before
// the deadline, sleeps until then, and checks the bucket once more before
// sending. A turn it doesn't use is given back.
func (t *Transport) waitTurn(req *http.Request, seg string, deadline time.Time) (*turn, error) {
	for {
		if err := req.Context().Err(); err != nil {
			return nil, err
		}
		at, booked, tooLate := t.reserve(seg, deadline)
		if tooLate {
			// Our own pace wouldn't reach this request before the deadline.
			return nil, t.maxWaitError(req, true)
		}
		if at.After(deadline) {
			// Auth0 is keeping this bucket closed for longer than the request may wait.
			return nil, t.maxWaitError(req, false)
		}
		if d := at.Sub(t.now()); d > 0 {
			err := t.sleep(req.Context(), d, t.wakeOn(booked))
			if errors.Is(err, errWoken) {
				t.release(booked) // The bucket paused: give the turn back, then wait unbooked.
				continue
			}
			if err != nil {
				t.release(booked)
				return nil, err
			}
		}
		if booked == nil {
			continue // The pause is over: try to book a turn.
		}
		if t.sendable(seg, booked) {
			return booked, nil
		}
		t.release(booked)
	}
}

// wakeOn returns the channel that wakes a booked request when its bucket pauses.
func (t *Transport) wakeOn(booked *turn) <-chan struct{} {
	if booked == nil || booked.counted == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return booked.counted.pausedSignal()
}

func (t *Transport) maxWaitError(req *http.Request, queued bool) error {
	return &MaxWaitError{
		Method:            req.Method,
		Path:              req.URL.Path,
		MaxWait:           t.cfg.MaxWait,
		RequestsPerSecond: t.cfg.RequestsPerSecond,
		Queued:            queued,
	}
}

// reserve books the earliest time every limit allows. If the bucket is closed
// (paused by a 429, or out of per-minute budget), it books nothing and says when
// to try again. If the earliest time is past the deadline, it books nothing and
// reports tooLate.
func (t *Transport) reserve(seg string, deadline time.Time) (at time.Time, booked *turn, tooLate bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now()
	b := t.buckets[t.segKey[seg]]
	if b != nil {
		var reopen time.Time
		if b.pausedUntil.After(now) {
			reopen = b.pausedUntil
		}
		if b.windowSpent(now) && b.windowEnd().After(reopen) {
			reopen = b.windowEnd()
		}
		if !reopen.IsZero() {
			return reopen.Add(t.jitter()), nil, false
		}
	}

	at = now
	for i := 0; i < 4; i++ { // Settle on a time all limits agree on.
		prev := at
		at = t.tokens.earliest(at)
		at = t.burst.earliest(at)
		if at.Equal(prev) {
			break
		}
	}
	if at.After(deadline) {
		return at, nil, true
	}

	t.tokens.reserve(at)
	t.burst.reserve(at, now)
	booked = &turn{at: at, held: true, counted: b}
	if b != nil {
		b.inflight++
	}
	return at, booked, false
}

// sendable reports whether the request's bucket is open right now. A request
// booked before its bucket was known gets counted against it here.
func (t *Transport) sendable(seg string, booked *turn) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	b := t.buckets[t.segKey[seg]]
	if b == nil {
		return true
	}
	if booked.counted != b {
		if booked.counted != nil && booked.counted.inflight > 0 {
			booked.counted.inflight--
		}
		booked.counted = b
		b.inflight++
	}
	now := t.now()
	if b.pausedUntil.After(now) {
		return false
	}
	// The count includes this request, so the check is >= 0, not > 0.
	return !b.windowEnd().After(now) || b.remaining-b.inflight >= 0
}

// release gives back a turn that won't be sent: its slot in the token bucket
// and window, and its in-flight count.
func (t *Transport) release(booked *turn) {
	if booked == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if booked.held {
		t.tokens.refund()
		t.burst.refund(booked.at)
		booked.held = false
	}
	t.uncountLocked(booked)
}

// uncount stops counting a request that was sent but got no response. Its turn
// was used, so it isn't given back.
func (t *Transport) uncount(booked *turn) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.uncountLocked(booked)
}

func (t *Transport) uncountLocked(booked *turn) {
	if booked != nil && booked.counted != nil {
		if booked.counted.inflight > 0 {
			booked.counted.inflight--
		}
		booked.counted = nil
	}
}

// observe reads a response's rate-limit headers into its bucket, and stops
// counting the request as in flight.
func (t *Transport) observe(seg string, booked *turn, resp *http.Response) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.uncountLocked(booked)

	now := t.now()
	limit, limitErr := strconv.Atoi(resp.Header.Get("X-RateLimit-Limit"))
	reset, _ := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64)
	resetAt := validReset(now, reset)

	if resp.StatusCode == http.StatusTooManyRequests {
		t.observeTooManyRequests(seg, now, resetAt, resp.Header.Get("Retry-After"))
		// Auth0 says the bucket we pace against is empty. Empty ours too, so the
		// pause doesn't end in a burst.
		if limitErr == nil && limit == t.cfg.Burst {
			t.tokens.drain(now)
		}
		return
	}

	if limitErr != nil || limit <= 0 {
		return
	}
	// A success describes its bucket's per-minute window. Groups with their own
	// bucket report their own limit, which keeps them apart.
	key := "limit:" + strconv.Itoa(limit)
	b := t.bucket(key)
	if old := t.segKey[seg]; old != "" && old != key {
		// Carry over a pause set before the segment's bucket was known.
		if prev := t.buckets[old]; prev != nil && prev.pausedUntil.After(b.pausedUntil) {
			b.pausedUntil = prev.pausedUntil
		}
	}
	t.segKey[seg] = key

	remaining, err := strconv.Atoi(resp.Header.Get("X-RateLimit-Remaining"))
	if err != nil || resetAt.IsZero() {
		return
	}
	switch {
	case resetAt.After(b.windowReset):
		b.windowReset, b.remaining = resetAt, remaining
	case resetAt.Equal(b.windowReset) && remaining < b.remaining:
		b.remaining = remaining // Headers arrive out of order: never raise Remaining.
	}
}

// observeTooManyRequests pauses the request's bucket after a 429: until its
// reset time if it has one, else for Retry-After, else for one second.
func (t *Transport) observeTooManyRequests(seg string, now, resetAt time.Time, retryAfter string) {
	key := t.segKey[seg]
	if key == "" {
		key = "segment:" + seg
		t.segKey[seg] = key
	}
	b := t.bucket(key)

	until := resetAt
	if until.IsZero() {
		until = now.Add(time.Second)
		if s, err := strconv.Atoi(retryAfter); err == nil && s > 0 {
			until = now.Add(time.Duration(min(s, int(maxRetryAfter/time.Second))) * time.Second)
		}
	}
	if floor := now.Add(minPause); until.Before(floor) {
		until = floor
	}
	if until.After(b.pausedUntil) {
		b.pausedUntil = until
		b.wakeWaiters()
	}
}

// validReset turns a unix-seconds reset header into a time, or the zero time if
// it's missing or too far ahead to be real.
func validReset(now time.Time, reset int64) time.Time {
	if reset <= 0 || reset > now.Add(maxResetAhead).Unix() {
		return time.Time{}
	}
	return time.Unix(reset, 0)
}

func (t *Transport) bucket(key string) *bucket {
	b := t.buckets[key]
	if b == nil {
		b = &bucket{}
		t.buckets[key] = b
	}
	return b
}

// pathSegment returns the first path segment after /api/v2/, e.g. "roles".
func pathSegment(req *http.Request) string {
	s := strings.TrimPrefix(req.URL.Path, "/api/v2/")
	if i := strings.IndexByte(s, '/'); i >= 0 {
		s = s[:i]
	}
	return s
}
