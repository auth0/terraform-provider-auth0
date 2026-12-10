package config

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/auth0/terraform-provider-auth0/internal/ratelimit"
)

func TestCustomClientWithRetriesUsesThePacerOnlyWhenConfigured(t *testing.T) {
	paced := customClientWithRetries(ratelimit.Config{RequestsPerSecond: 2, Burst: 10})
	logging, ok := paced.Transport.(*rateLimitLoggingTransport)
	require.True(t, ok)
	_, isPacer := logging.transport.(*ratelimit.Transport)
	assert.False(t, isPacer, "the pacer sits inside the server-error retries, not outside them")

	unpaced := customClientWithRetries(ratelimit.Config{})
	logging, ok = unpaced.Transport.(*rateLimitLoggingTransport)
	require.True(t, ok)
	_, isPacer = logging.transport.(*ratelimit.Transport)
	assert.False(t, isPacer)
}

func TestServerErrorRetriesArePaced(t *testing.T) {
	var mu sync.Mutex
	var hits []time.Time
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		hits = append(hits, time.Now())
		mu.Unlock()
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)

	// One request per second: the three server-error retries must each wait for a turn.
	client := customClientWithRetries(ratelimit.Config{RequestsPerSecond: 1, Burst: 1})
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/v2/roles", nil)
	require.NoError(t, err)
	resp, err := client.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}

	mu.Lock()
	defer mu.Unlock()
	require.Len(t, hits, 4, "one request plus three server-error retries")
	for i := 1; i < len(hits); i++ {
		assert.GreaterOrEqual(t, hits[i].Sub(hits[i-1]), 900*time.Millisecond, "retry %d waited for its turn", i)
	}
}

func TestMaxWaitIsNotRetriedAsAServerError(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("X-RateLimit-Limit", "10")
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Unix()+1, 10))
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(srv.Close)

	client := customClientWithRetries(ratelimit.Config{RequestsPerSecond: 10, MaxWait: 1500 * time.Millisecond})
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/v2/roles", nil)
	require.NoError(t, err)

	start := time.Now()
	_, err = client.Do(req)

	var maxWaitErr *ratelimit.MaxWaitError
	require.ErrorAs(t, err, &maxWaitErr)
	assert.Less(t, time.Since(start), 4*time.Second, "max_wait ends the request; it isn't retried as a server error")
}
