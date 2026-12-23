package ratelimit

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The fake servers below model the limits measured on real tenants, sped up so
// the tests run in a few seconds: a fixed per-second window, a token bucket
// (like the free test tenant: burst 10, slow refill), and a per-minute window
// that another caller has partly used.

type counts struct {
	ok, limited int64
	mu          sync.Mutex
	arrivals    []time.Time
}

func (c *counts) record(status int) {
	c.mu.Lock()
	c.arrivals = append(c.arrivals, time.Now())
	c.mu.Unlock()
	if status == http.StatusTooManyRequests {
		atomic.AddInt64(&c.limited, 1)
	} else {
		atomic.AddInt64(&c.ok, 1)
	}
}

// tokenBucketServer allows capacity requests at once and refills at rate per second.
func tokenBucketServer(t *testing.T, capacity int, rate float64, drained bool) (*httptest.Server, *counts) {
	t.Helper()
	c := &counts{}
	var mu sync.Mutex
	tokens := float64(capacity)
	if drained {
		tokens = 0
	}
	last := time.Now()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		now := time.Now()
		tokens += now.Sub(last).Seconds() * rate
		if tokens > float64(capacity) {
			tokens = float64(capacity)
		}
		last = now
		allowed := tokens >= 1
		if allowed {
			tokens--
		}
		mu.Unlock()

		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(now.Unix()+1, 10))
		if !allowed {
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(capacity))
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			c.record(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("X-RateLimit-Limit", "1000")
		w.WriteHeader(http.StatusOK)
		c.record(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv, c
}

// fixedWindowServer allows limit requests per wall-clock second.
func fixedWindowServer(t *testing.T, limit int) (*httptest.Server, *counts) {
	t.Helper()
	c := &counts{}
	var mu sync.Mutex
	var second int64
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		now := time.Now().Unix()
		if now != second {
			second, n = now, 0
		}
		n++
		over := n > limit
		mu.Unlock()

		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(now+1, 10))
		if over {
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
			w.WriteHeader(http.StatusTooManyRequests)
			c.record(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("X-RateLimit-Limit", "1000")
		w.WriteHeader(http.StatusOK)
		c.record(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv, c
}

// load sends total GET requests to url, spread across the given number of workers, and returns any errors.
func load(t *testing.T, rt http.RoundTripper, url string, workers, total int) []error {
	t.Helper()
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error
	jobs := make(chan struct{}, total)
	for i := 0; i < total; i++ {
		jobs <- struct{}{}
	}
	close(jobs)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				req, err := http.NewRequest(http.MethodGet, url, nil)
				require.NoError(t, err)
				resp, err := rt.RoundTrip(req)
				if err != nil {
					mu.Lock()
					errs = append(errs, err)
					mu.Unlock()
					continue
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
			}
		}()
	}
	wg.Wait()
	return errs
}

// maxInWindow returns the most arrivals seen in any half-open window of length w.
func maxInWindow(ts []time.Time, w time.Duration) int {
	best, j := 0, 0
	for i, t := range ts {
		for !ts[j].After(t.Add(-w)) {
			j++
		}
		if n := i - j + 1; n > best {
			best = n
		}
	}
	return best
}

func TestConfigNormalized(t *testing.T) {
	assert.False(t, Config{}.Enabled())
	assert.True(t, Config{RequestsPerSecond: 2}.Enabled())

	c := Config{RequestsPerSecond: 2.5}.Normalized()
	assert.Equal(t, 3, c.Burst, "burst defaults to the rate, rounded up")
	assert.Equal(t, DefaultMaxWait, c.MaxWait)

	c = Config{RequestsPerSecond: 0.5}.Normalized()
	assert.Equal(t, 1, c.Burst)

	c = Config{RequestsPerSecond: 2, Burst: 10, MaxWait: time.Minute}.Normalized()
	assert.Equal(t, 10, c.Burst)
	assert.Equal(t, time.Minute, c.MaxWait)
}

func TestNoTooManyRequestsOnTokenBucket(t *testing.T) {
	t.Parallel()
	srv, c := tokenBucketServer(t, 10, 20, false)
	errs := load(t, New(http.DefaultTransport, Config{RequestsPerSecond: 20, Burst: 10}), srv.URL+"/api/v2/roles", 10, 60)

	assert.Empty(t, errs)
	assert.Equal(t, int64(60), c.ok)
	assert.Zero(t, c.limited, "pacing at the refill rate should get no 429s")
}

func TestFreshProcessStartsCarefully(t *testing.T) {
	t.Parallel()
	// A previous command has just emptied the bucket. A full-burst start would draw 429s.
	srv, c := tokenBucketServer(t, 10, 20, true)
	errs := load(t, New(http.DefaultTransport, Config{RequestsPerSecond: 20, Burst: 10}), srv.URL+"/api/v2/roles", 10, 30)

	assert.Empty(t, errs)
	assert.Equal(t, int64(30), c.ok)
	assert.LessOrEqual(t, c.limited, int64(1))
}

func TestNoTooManyRequestsOnFixedWindow(t *testing.T) {
	t.Parallel()
	srv, c := fixedWindowServer(t, 20)
	errs := load(t, New(http.DefaultTransport, Config{RequestsPerSecond: 20, Burst: 20}), srv.URL+"/api/v2/roles", 20, 60)

	assert.Empty(t, errs)
	assert.Equal(t, int64(60), c.ok)
	assert.Zero(t, c.limited)
}

func TestBurstHoldsOnArrivalTimes(t *testing.T) {
	t.Parallel()
	srv, c := fixedWindowServer(t, 1000)
	rt := New(http.DefaultTransport, Config{RequestsPerSecond: 5, Burst: 8})
	// Let saved turns build up, so the run starts with a burst and the
	// per-second cap is what holds it back.
	time.Sleep(1500 * time.Millisecond)
	errs := load(t, rt, srv.URL+"/api/v2/roles", 10, 30)
	require.Empty(t, errs)

	c.mu.Lock()
	defer c.mu.Unlock()
	// The pacer sends at most burst-1 per second, which leaves one slot for
	// requests that reach the server later than they were sent.
	assert.LessOrEqual(t, maxInWindow(c.arrivals, time.Second), 8, "never more than the burst in any second")
	// 7 saved turns, then 23 more at 5 per second: at least ~4.6 s.
	assert.GreaterOrEqual(t, c.arrivals[len(c.arrivals)-1].Sub(c.arrivals[0]), 4300*time.Millisecond)
}

func TestWaitsForPerMinuteBudget(t *testing.T) {
	t.Parallel()
	// A sustained window (2 s here, a minute in production) that another caller
	// has mostly used up: 25 of 30 gone.
	const budget, used, span = 30, 25, 2
	c := &counts{}
	var mu sync.Mutex
	winStart := time.Now().Unix()
	n := used
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		now := time.Now().Unix()
		if now >= winStart+span {
			winStart, n = now, 0
		}
		n++
		remaining := budget - n
		reset := winStart + span
		mu.Unlock()

		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(budget))
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset, 10))
		if remaining < 0 {
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			c.record(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		w.WriteHeader(http.StatusOK)
		c.record(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	errs := load(t, New(http.DefaultTransport, Config{RequestsPerSecond: 100, Burst: 5}), srv.URL+"/api/v2/roles", 5, 20)

	assert.Empty(t, errs)
	assert.Equal(t, int64(20), c.ok)
	// Only the first requests, sent before any response showed the budget, can overshoot.
	assert.LessOrEqual(t, c.limited, int64(5))
}

func TestOnlyTheLimitedBucketPauses(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v2/organizations") {
			w.Header().Set("X-RateLimit-Limit", "10")
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Unix()+2, 10))
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("X-RateLimit-Limit", "1000")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	rt := New(http.DefaultTransport, Config{RequestsPerSecond: 100, Burst: 50, MaxWait: 1500 * time.Millisecond})

	var orgs sync.WaitGroup
	orgs.Add(1)
	go func() {
		defer orgs.Done()
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v2/organizations", nil)
		resp, err := rt.RoundTrip(req)
		if err == nil {
			_ = resp.Body.Close()
		}
	}()
	t.Cleanup(orgs.Wait)
	time.Sleep(100 * time.Millisecond) // Let the organizations request draw its 429.

	start := time.Now()
	errs := load(t, rt, srv.URL+"/api/v2/roles", 5, 20)
	assert.Empty(t, errs)
	assert.Less(t, time.Since(start), time.Second, "/roles must not wait for the /organizations pause")
}

func TestMaxWaitAfterTooManyRequests(t *testing.T) {
	t.Parallel()
	var hits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&hits, 1)
		w.Header().Set("X-RateLimit-Limit", "10")
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Unix()+1, 10))
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(srv.Close)

	rt := New(http.DefaultTransport, Config{RequestsPerSecond: 10, MaxWait: 1500 * time.Millisecond})
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/v2/roles", nil)
	require.NoError(t, err)

	start := time.Now()
	_, err = rt.RoundTrip(req)

	var maxWaitErr *MaxWaitError
	require.ErrorAs(t, err, &maxWaitErr)
	assert.False(t, maxWaitErr.Queued, "the tenant was rate limiting, not our own queue")
	assert.Contains(t, err.Error(), "stayed used up for longer than rate_limit.max_wait (1.5s)")
	assert.Contains(t, err.Error(), "GET /api/v2/roles")
	assert.Less(t, time.Since(start), 4*time.Second)
	assert.GreaterOrEqual(t, atomic.LoadInt64(&hits), int64(2), "it retries until max_wait")
}

func TestMaxWaitWhileQueued(t *testing.T) {
	t.Parallel()
	srv, c := fixedWindowServer(t, 1000)
	// 1 request per 2 s: the second request in the queue would wait past 300 ms.
	rt := New(http.DefaultTransport, Config{RequestsPerSecond: 0.5, Burst: 1, MaxWait: 300 * time.Millisecond})

	errs := load(t, rt, srv.URL+"/api/v2/roles", 5, 5)

	require.Len(t, errs, 4)
	for _, err := range errs {
		var maxWaitErr *MaxWaitError
		require.True(t, errors.As(err, &maxWaitErr), "unexpected error: %v", err)
		assert.True(t, maxWaitErr.Queued, "waiting for a turn at our own rate")
		assert.Contains(t, err.Error(), "for its turn at rate_limit.requests_per_second (0.5)")
	}

	assert.Equal(t, int64(1), c.ok, "requests that would wait too long are never sent")

	// The rejected requests held no turns: once the one turn in use has passed,
	// the next request goes straight through.
	time.Sleep(2100 * time.Millisecond)
	assert.Empty(t, load(t, rt, srv.URL+"/api/v2/roles", 1, 1))
	assert.Equal(t, int64(2), c.ok)
}

func TestContextCancelWhileQueued(t *testing.T) {
	t.Parallel()
	srv, _ := fixedWindowServer(t, 1000)
	rt := New(http.DefaultTransport, Config{RequestsPerSecond: 0.5, Burst: 1})

	first, err := http.NewRequest(http.MethodGet, srv.URL+"/api/v2/roles", nil)
	require.NoError(t, err)
	resp, err := rt.RoundTrip(first) // Uses the only turn.
	require.NoError(t, err)
	_ = resp.Body.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	second, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v2/roles", nil)
	require.NoError(t, err)

	start := time.Now()
	_, err = rt.RoundTrip(second)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), time.Second)
}

func TestRetryResendsTheBody(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		first := len(bodies) == 1
		mu.Unlock()
		if first {
			w.Header().Set("X-RateLimit-Limit", "10")
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Unix(), 10))
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(srv.Close)

	rt := New(http.DefaultTransport, Config{RequestsPerSecond: 10})
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/v2/roles", strings.NewReader(`{"name":"admin"}`))
	require.NoError(t, err)

	resp, err := rt.RoundTrip(req)
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, []string{`{"name":"admin"}`, `{"name":"admin"}`}, bodies)
}

func okResponse(remaining int, reset time.Time) *http.Response {
	h := http.Header{}
	h.Set("X-RateLimit-Limit", "1000")
	h.Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
	h.Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
	return &http.Response{StatusCode: http.StatusOK, Header: h, Body: io.NopCloser(strings.NewReader(""))}
}

func TestInFlightCountIsExact(t *testing.T) {
	tr, clock := fixedClock(Config{RequestsPerSecond: 1000, Burst: 1000})
	now := *clock
	reset := now.Add(30 * time.Second)

	deadline := now.Add(time.Minute)

	// A is booked before any response has shown which bucket "roles" is in, so it isn't counted.
	_, turnA, _ := tr.reserve("roles", deadline)
	assert.Nil(t, turnA.counted)
	// B's response maps "roles" to its bucket.
	_, turnB, _ := tr.reserve("roles", deadline)
	tr.observe("roles", turnB, okResponse(100, reset))
	// C is counted against that bucket.
	_, turnC, _ := tr.reserve("roles", deadline)
	require.NotNil(t, turnC.counted)
	b := turnC.counted
	assert.Equal(t, 1, b.inflight)

	// A's late response must not uncount C.
	tr.observe("roles", turnA, okResponse(99, reset))
	assert.Equal(t, 1, b.inflight)

	tr.observe("roles", turnC, okResponse(98, reset))
	assert.Equal(t, 0, b.inflight)
}

func TestSpentWindowAllowsForClockSkew(t *testing.T) {
	// 300 ms into a second. The reset header has whole seconds, so a reset at
	// the start of this second is 300 ms in the past.
	tr, clock := fixedClock(Config{RequestsPerSecond: 1000, Burst: 1000})
	*clock = clock.Add(300 * time.Millisecond)
	now := *clock

	deadline := now.Add(time.Minute)
	_, first, _ := tr.reserve("roles", deadline)
	tr.observe("roles", first, okResponse(0, now))

	// The provider's clock says the window has reset, but Auth0's may not have yet.
	at, booked, _ := tr.reserve("roles", deadline)
	assert.Nil(t, booked, "a just-spent window is not trusted to have reset")
	assert.Equal(t, now.Add(200*time.Millisecond), at)

	*clock = now.Add(time.Second)
	_, booked, _ = tr.reserve("roles", deadline)
	assert.NotNil(t, booked, "past the skew allowance the window is fresh")
}

// fixedClock returns a transport with a controllable clock and no jitter.
func fixedClock(cfg Config) (*Transport, *time.Time) {
	now := time.Unix(1_800_000_000, 0)
	tr := New(http.DefaultTransport, cfg)
	tr.now = func() time.Time { return now }
	tr.jitter = func() time.Duration { return 0 }
	tr.tokens.tat = now.Add(tr.tokens.tau) // Re-anchor the careful start to the fake clock.
	return tr, &now
}

func TestRejectedTurnsAreGivenBack(t *testing.T) {
	t.Parallel()
	srv, c := fixedWindowServer(t, 1000)
	rt := New(http.DefaultTransport, Config{RequestsPerSecond: 2, Burst: 1, MaxWait: 600 * time.Millisecond})

	require.Empty(t, load(t, rt, srv.URL+"/api/v2/roles", 1, 1))
	// Ten at once: one more fits before the deadline, the rest are rejected.
	errs := load(t, rt, srv.URL+"/api/v2/roles", 10, 10)
	assert.Len(t, errs, 9)

	// The rejected requests must not hold their turns: after a short idle, the
	// next request goes straight through.
	time.Sleep(time.Second)
	start := time.Now()
	assert.Empty(t, load(t, rt, srv.URL+"/api/v2/roles", 1, 1))
	assert.Less(t, time.Since(start), 300*time.Millisecond)
	assert.Equal(t, int64(3), c.ok)
}

func TestCancelledTurnIsGivenBack(t *testing.T) {
	t.Parallel()
	srv, _ := fixedWindowServer(t, 1000)
	rt := New(http.DefaultTransport, Config{RequestsPerSecond: 1, Burst: 1})

	require.Empty(t, load(t, rt, srv.URL+"/api/v2/roles", 1, 1)) // Uses the turn at 0 s.

	// The second request books the turn at ~1 s, then is cancelled.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	second, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v2/roles", nil)
	require.NoError(t, err)
	_, err = rt.RoundTrip(second)
	require.ErrorIs(t, err, context.DeadlineExceeded)

	// The third request gets the turn the second gave back (~1 s), not the one after (~2 s).
	start := time.Now()
	require.Empty(t, load(t, rt, srv.URL+"/api/v2/roles", 1, 1))
	assert.Less(t, time.Since(start), 1300*time.Millisecond)
}

func TestTooManyRequestsWithoutLimitHeader(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var hits []time.Time
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		hits = append(hits, time.Now())
		first := len(hits) == 1
		mu.Unlock()
		if first {
			// A proxy-style 429: Retry-After only, no X-RateLimit headers.
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	require.Empty(t, load(t, New(http.DefaultTransport, Config{RequestsPerSecond: 50}), srv.URL+"/api/v2/roles", 1, 1))

	mu.Lock()
	defer mu.Unlock()
	require.Len(t, hits, 2, "one 429, then one retry")
	assert.GreaterOrEqual(t, hits[1].Sub(hits[0]), 900*time.Millisecond, "the retry honours Retry-After")
}

func TestRetryResendsABodyWithoutGetBody(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		first := len(bodies) == 1
		mu.Unlock()
		if first {
			w.Header().Set("X-RateLimit-Limit", "10")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(srv.Close)

	// A multi-reader isn't one of the body types http.NewRequest knows how to replay.
	body := io.MultiReader(strings.NewReader(`{"name":`), strings.NewReader(`"admin"}`))
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/v2/roles", body)
	require.NoError(t, err)
	require.Nil(t, req.GetBody)

	resp, err := New(http.DefaultTransport, Config{RequestsPerSecond: 10}).RoundTrip(req)
	require.NoError(t, err)
	_ = resp.Body.Close()

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, []string{`{"name":"admin"}`, `{"name":"admin"}`}, bodies)
}

func TestRequestBookedBeforeItsBucketIsKnownIsCountedAtSend(t *testing.T) {
	tr, now := fixedClock(Config{RequestsPerSecond: 1000, Burst: 1000})
	deadline := now.Add(time.Minute)
	reset := now.Add(30 * time.Second)

	_, turnA, _ := tr.reserve("roles", deadline) // Bucket not known yet: not counted.
	_, turnB, _ := tr.reserve("roles", deadline)
	tr.observe("roles", turnB, okResponse(1, reset)) // One request left this minute.
	_, turnC, _ := tr.reserve("roles", deadline)
	require.True(t, tr.sendable("roles", turnC), "C takes the last request")

	assert.False(t, tr.sendable("roles", turnA), "A must not go out too: the minute has 1 left and C has it")
	assert.Equal(t, turnC.counted, turnA.counted, "A is now counted against the bucket")
}

func TestMalformedResetIsIgnored(t *testing.T) {
	tr, now := fixedClock(Config{RequestsPerSecond: 10})
	h := http.Header{}
	h.Set("X-RateLimit-Limit", "10")
	h.Set("X-RateLimit-Reset", strconv.FormatInt(now.Unix()*1000, 10)) // Milliseconds by mistake.
	tr.observe("roles", nil, &http.Response{StatusCode: http.StatusTooManyRequests, Header: h})

	b := tr.buckets[tr.segKey["roles"]]
	require.NotNil(t, b)
	assert.Equal(t, now.Add(time.Second), b.pausedUntil, "a reset time years ahead is ignored; the pause falls back to 1 s")

	// The same for a success: no per-minute window is taken from it.
	tr.observe("users", nil, okResponse(0, now.Add(24*time.Hour)))
	assert.True(t, tr.buckets["limit:1000"].windowReset.IsZero())
}

func TestRetryAfterIsCapped(t *testing.T) {
	tr, now := fixedClock(Config{RequestsPerSecond: 10})
	h := http.Header{}
	h.Set("Retry-After", "86400")
	tr.observe("roles", nil, &http.Response{StatusCode: http.StatusTooManyRequests, Header: h})

	assert.Equal(t, now.Add(time.Minute), tr.buckets[tr.segKey["roles"]].pausedUntil)
}

func TestPauseSurvivesBucketChange(t *testing.T) {
	tr, now := fixedClock(Config{RequestsPerSecond: 10})
	h := http.Header{}
	h.Set("Retry-After", "5")
	// A 429 arrives before any success has shown which bucket "roles" is in.
	tr.observe("roles", nil, &http.Response{StatusCode: http.StatusTooManyRequests, Header: h})
	// An earlier request's success, answered late, now maps "roles" to its bucket.
	tr.observe("roles", nil, okResponse(500, now.Add(30*time.Second)))

	b := tr.buckets[tr.segKey["roles"]]
	assert.Equal(t, "limit:1000", tr.segKey["roles"])
	assert.Equal(t, now.Add(5*time.Second), b.pausedUntil, "the pause carries over to the bucket")
}

func TestDrainLeavesNoSavedTurns(t *testing.T) {
	tr, now := fixedClock(Config{RequestsPerSecond: 2, Burst: 10})
	*now = now.Add(time.Minute) // Idle: saved turns build up.
	assert.Equal(t, *now, tr.tokens.earliest(*now))

	tr.tokens.drain(*now)
	assert.Equal(t, now.Add(500*time.Millisecond), tr.tokens.earliest(*now))
}

func TestEarlyRefundKeepsThePerSecondCap(t *testing.T) {
	// Rate 2, burst 4: at most 3 sends in any second.
	tr, now := fixedClock(Config{RequestsPerSecond: 2, Burst: 4})
	*now = now.Add(time.Minute) // Idle: saved turns are available.
	deadline := now.Add(time.Minute)

	for i := 0; i < 3; i++ { // A, B and C go at once.
		at, _, _ := tr.reserve("roles", deadline)
		assert.Equal(t, *now, at)
	}
	_, d, _ := tr.reserve("roles", deadline) // D waits a second for the cap.
	assert.True(t, d.at.After(*now))
	tr.release(d) // D is cancelled while it waits.

	// E must still wait: A, B and C were sent within the last second.
	e, _, _ := tr.reserve("roles", deadline)
	assert.False(t, e.Before(now.Add(time.Second)), "E would make 4 sends in one second")
}

func TestPausedBucketWakesItsWaiters(t *testing.T) {
	t.Parallel()
	var orgHits int64
	arrived, pause := make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v2/organizations") {
			if atomic.AddInt64(&orgHits, 1) == 1 {
				w.Header().Set("X-RateLimit-Limit", "100")
				w.WriteHeader(http.StatusOK)
				return
			}
			if atomic.LoadInt64(&orgHits) == 2 {
				close(arrived)
				<-pause // Hold it until the test is ready.
			}
			w.Header().Set("X-RateLimit-Limit", "10")
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("X-RateLimit-Limit", "1000")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	rt := New(http.DefaultTransport, Config{RequestsPerSecond: 2, Burst: 2, MaxWait: 5 * time.Second})

	// Map "organizations" to its own bucket, then queue requests behind a 429.
	require.Empty(t, load(t, rt, srv.URL+"/api/v2/organizations", 1, 1))
	var orgs sync.WaitGroup
	orgs.Add(1)
	go func() { defer orgs.Done(); _ = load(t, rt, srv.URL+"/api/v2/organizations", 10, 10) }()
	<-arrived    // One is at the server; the rest have booked turns behind it.
	close(pause) // Its 429 pauses the bucket for 30 s.
	time.Sleep(100 * time.Millisecond)

	// The paused requests gave their turns back, so /roles isn't stuck behind them.
	start := time.Now()
	require.Empty(t, load(t, rt, srv.URL+"/api/v2/roles", 1, 1))
	assert.Less(t, time.Since(start), time.Second)
	orgs.Wait()
}

func TestResetUpToTwoMinutesAheadIsHonoured(t *testing.T) {
	tr, now := fixedClock(Config{RequestsPerSecond: 10})
	h := http.Header{}
	h.Set("X-RateLimit-Limit", "10")
	h.Set("X-RateLimit-Reset", strconv.FormatInt(now.Add(90*time.Second).Unix(), 10))
	tr.observe("roles", nil, &http.Response{StatusCode: http.StatusTooManyRequests, Header: h})

	assert.Equal(t, now.Add(90*time.Second), tr.buckets[tr.segKey["roles"]].pausedUntil)
}

func TestCancelledRequestUsesNoTurn(t *testing.T) {
	t.Parallel()
	srv, c := fixedWindowServer(t, 1000)
	rt := New(http.DefaultTransport, Config{RequestsPerSecond: 1, Burst: 1})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v2/roles", nil)
	require.NoError(t, err)
	_, err = rt.RoundTrip(req)
	require.ErrorIs(t, err, context.Canceled)

	// The single turn is still free.
	start := time.Now()
	require.Empty(t, load(t, rt, srv.URL+"/api/v2/roles", 1, 1))
	assert.Less(t, time.Since(start), 300*time.Millisecond)
	assert.Equal(t, int64(1), c.ok)
}
