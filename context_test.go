// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

// newContextTestClient returns a client whose base URL is srv.
func newContextTestClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.setBaseUrl(srv.URL); err != nil {
		t.Fatal(err)
	}
	return c
}

// A deadline ends an in-flight request that the server never answers.
func TestExchangesService_GetExchanges_ContextDeadline(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	c := newContextTestClient(t, srv)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, _, err := c.ExchangesService.GetExchanges(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("returned after %v, want prompt cancellation", elapsed)
	}
}

// A deadline ends the wait between retries of a 503.
func TestOhlcvService_GetOhlcv_ContextEndsRetries(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := newContextTestClient(t, srv)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, _, err := c.OhlcvService.GetOhlcv(ctx, "AAPL", nil, GetFormatJson(), nil, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("returned after %v, want prompt cancellation", elapsed)
	}
	if got := hits.Load(); got > 2 {
		t.Errorf("server saw %d requests after the deadline, want at most 2", got)
	}
}

// A deadline that comes before the limiter would allow the next request ends
// the wait, and the error still matches the context's error.
func TestTickerService_GetTickers_ContextEndsLimiterWait(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c := newContextTestClient(t, srv)
	limiter := rate.NewLimiter(rate.Every(time.Hour), 1)
	limiter.Allow() // spend the only token
	c.limiter.Store(limiter)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, _, err := c.TickerService.GetTickers(ctx, "US", GetFormatJson())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("returned after %v, want prompt cancellation", elapsed)
	}
	if got := hits.Load(); got != 0 {
		t.Errorf("server saw %d requests, want 0", got)
	}
}

// A context that is already cancelled sends no request.
func TestBulkEodService_GetBulkEod_CancelledContext(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c := newContextTestClient(t, srv)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, _, err := c.BulkEodService.GetBulkEod(ctx, GetPtrString("US"), GetFormatJson())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if got := hits.Load(); got != 0 {
		t.Errorf("server saw %d requests, want 0", got)
	}
}
