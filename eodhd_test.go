// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"errors"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestClient_ApplyOptions(t *testing.T) {
	c, err := NewClient("test-token", SetPercentOfRateLimit(0.90))
	if err != nil {
		t.Error(err)
	}

	limitRounded := math.Round(c.maxPercentOfLimit*100) / 100
	burstRounded := math.Round(c.limiterBurst*100) / 100

	if limitRounded != 0.90 {
		t.Errorf("expected max rate limit percent to be 0.90, got %f", limitRounded)
	}
	if burstRounded != 0.10 {
		t.Errorf("expected limiter burst to be 0.10, got %f", burstRounded)
	}
}

func TestClient_Do_ErrorStatusCodes(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, body: "Invalid API token"},
		{name: "forbidden", status: http.StatusForbidden, body: "Access denied"},
		{name: "not_found", status: http.StatusNotFound, body: "Ticker not found"},
		{name: "rate_limited", status: http.StatusTooManyRequests, body: "Rate limit exceeded"},
		{name: "server_error", status: http.StatusInternalServerError, body: "Internal error"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(RateLimitHeader, "1000")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			c, err := NewClient("test-token")
			if err != nil {
				t.Fatal(err)
			}
			c.client.RetryMax = 0
			c.client.Logger = nil

			req, err := c.NewGetRequest(context.Background(), srv.URL+"/test?fmt=json", nil)
			if err != nil {
				t.Fatal(err)
			}

			var out map[string]interface{}
			resp, err := c.Do(req, &out)
			if err == nil {
				t.Fatalf("expected APIError for status %d, got nil", tc.status)
			}
			if resp == nil || resp.StatusCode != tc.status {
				t.Fatalf("expected response with status %d, got %v", tc.status, resp)
			}

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != tc.status {
				t.Errorf("expected status %d, got %d", tc.status, apiErr.StatusCode)
			}
			if apiErr.Body != tc.body {
				t.Errorf("expected body %q, got %q", tc.body, apiErr.Body)
			}
			if !strings.Contains(apiErr.Error(), tc.body) {
				t.Errorf("expected error string %q to contain %q", apiErr.Error(), tc.body)
			}
		})
	}
}

func TestNewClient_EmptyToken(t *testing.T) {
	cases := []struct {
		name  string
		token string
	}{
		{name: "empty", token: ""},
		{name: "whitespace", token: "   \t\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := NewClient(tc.token)
			if err == nil {
				t.Fatalf("expected error for %s token, got nil", tc.name)
			}
			if c != nil {
				t.Errorf("expected nil client on error, got %v", c)
			}
		})
	}
}

func TestClient_Getters(t *testing.T) {
	c, err := NewClient("my-secret-token")
	if err != nil {
		t.Fatal(err)
	}

	if got := c.GetApiToken(); got != "my-secret-token" {
		t.Errorf("expected token %q, got %q", "my-secret-token", got)
	}
	if got := c.GetCountryCode(); got != "US" {
		t.Errorf("expected country code %q, got %q", "US", got)
	}
	if got := c.GetBaseUrl().String(); got != defaultBaseUrl {
		t.Errorf("expected base url %q, got %q", defaultBaseUrl, got)
	}
	if got := c.GetDefaultFormat(); got != formatCSV {
		t.Errorf("expected default format %q, got %q", formatCSV, got)
	}
}

func TestClient_NewGetRequest(t *testing.T) {
	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}

	headers := map[string]string{"X-Custom": "value"}
	req, err := c.NewGetRequest(context.Background(), "https://eodhd.com/api/test", &headers)
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodGet {
		t.Errorf("expected GET, got %s", req.Method)
	}
	if got := req.Header.Get("User-Agent"); got != userAgent {
		t.Errorf("expected User-Agent %q, got %q", userAgent, got)
	}
	if got := req.Header.Get("X-Custom"); got != "value" {
		t.Errorf("expected X-Custom %q, got %q", "value", got)
	}
}

func TestResponse_SetHeaderValues(t *testing.T) {
	h := make(http.Header)
	h.Set(RateLimitHeader, "1000")
	h.Set(RateLimitRemainingHeader, "950")

	resp := &Response{Response: &http.Response{Header: h}}
	resp.SetHeaderValues()

	if resp.RateLimit != 1000 {
		t.Errorf("expected RateLimit 1000, got %d", resp.RateLimit)
	}
	if resp.RateLimitRemaining != 950 {
		t.Errorf("expected RateLimitRemaining 950, got %d", resp.RateLimitRemaining)
	}
}

func TestClient_Do_JSONAndCSV(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(RateLimitHeader, "1000")
			w.Header().Set(RateLimitRemainingHeader, "999")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"date":"2024-01-02","open":100,"high":105,"low":99,"close":104,"adjusted_close":104,"volume":1000}]`))
		}))
		defer srv.Close()

		c, err := NewClient("test-token")
		if err != nil {
			t.Fatal(err)
		}
		req, err := c.NewGetRequest(context.Background(), srv.URL+"/eod/AAPL.US?fmt=json", nil)
		if err != nil {
			t.Fatal(err)
		}
		var data []*Ohlcv
		resp, err := c.Do(req, &data)
		if err != nil {
			t.Fatal(err)
		}
		if resp.RateLimit != 1000 || resp.RateLimitRemaining != 999 {
			t.Errorf("unexpected rate limit headers: %d / %d", resp.RateLimit, resp.RateLimitRemaining)
		}
		if len(data) != 1 || data[0].Close != 104 {
			t.Fatalf("unexpected decoded data: %+v", data)
		}
	})

	t.Run("csv", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(RateLimitHeader, "1000")
			_, _ = w.Write([]byte("Date,Open,High,Low,Close,Adjusted_close,Volume\n2024-01-02,100,105,99,104,104,1000\n"))
		}))
		defer srv.Close()

		c, err := NewClient("test-token")
		if err != nil {
			t.Fatal(err)
		}
		req, err := c.NewGetRequest(context.Background(), srv.URL+"/eod/AAPL.US?fmt=csv", nil)
		if err != nil {
			t.Fatal(err)
		}
		var data []*Ohlcv
		_, err = c.Do(req, &data)
		if err != nil {
			t.Fatal(err)
		}
		if len(data) != 1 || data[0].Date != "2024-01-02" {
			t.Fatalf("unexpected decoded csv data: %+v", data)
		}
	})
}

func TestClient_Do_PacesRequestsAfterFirstResponse(t *testing.T) {
	// 1200/min at 100% of the limit is 20 requests/s with a burst of 1,
	// so requests after the first full bucket must be at least 50ms apart.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(RateLimitHeader, "1200")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c, err := NewClient("test-token", SetPercentOfRateLimit(1))
	if err != nil {
		t.Fatal(err)
	}

	do := func() {
		t.Helper()
		req, err := c.NewGetRequest(context.Background(), srv.URL+"/eod/AAPL.US?fmt=json", nil)
		if err != nil {
			t.Fatal(err)
		}
		var data []*Ohlcv
		if _, err := c.Do(req, &data); err != nil {
			t.Fatal(err)
		}
	}

	do() // first request learns the limit and is not throttled

	const paced = 5
	start := time.Now()
	for i := 0; i < paced; i++ {
		do()
	}
	elapsed := time.Since(start)

	// One request uses the burst; the other paced-1 wait 50ms each.
	minElapsed := time.Duration(paced-1) * 50 * time.Millisecond * 9 / 10
	if elapsed < minElapsed {
		t.Errorf("%d requests after the first took %v, want at least %v", paced, elapsed, minElapsed)
	}
}

func TestClient_ReusesConnections(t *testing.T) {
	var connections atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[]`))
	}))
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	srv.Start()
	defer srv.Close()

	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		req, err := c.NewGetRequest(context.Background(), srv.URL+"/eod/AAPL.US?fmt=json", nil)
		if err != nil {
			t.Fatal(err)
		}
		var data []*Ohlcv
		if _, err := c.Do(req, &data); err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
	}
	if got := connections.Load(); got != 1 {
		t.Fatalf("5 sequential requests opened %d connections, want 1", got)
	}
}

func TestClient_Do_WithoutRateLimitHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		req, err := c.NewGetRequest(context.Background(), srv.URL+"/eod/AAPL.US?fmt=json", nil)
		if err != nil {
			t.Fatal(err)
		}
		var data []*Ohlcv
		if _, err := c.Do(req, &data); err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
	}
}

func TestClient_Do_ZeroPercentOfRateLimitDoesNotBlock(t *testing.T) {
	// 1000/min with p = 0 gives a limit of 0 and a burst of 16. Send more
	// requests than the burst; none may block or fail.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(RateLimitHeader, "1000")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c, err := NewClient("test-token", SetPercentOfRateLimit(0))
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	for i := 0; i < 30; i++ {
		req, err := c.NewGetRequest(ctx, srv.URL+"/eod/AAPL.US?fmt=json", nil)
		if err != nil {
			t.Fatal(err)
		}
		var data []*Ohlcv
		if _, err := c.Do(req, &data); err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
	}
}

func TestClient_Do_TransportErrorRedactsToken(t *testing.T) {
	const token = "SECRET-TOKEN-123"
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	deadURL := srv.URL
	srv.Close() // nothing listens here now

	c, err := NewClient(token)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.setBaseUrl(deadURL); err != nil {
		t.Fatal(err)
	}

	_, _, err = c.OhlcvService.GetOhlcv(context.Background(), "AAPL", nil, nil, nil, nil)
	if err == nil {
		t.Fatal("expected a transport error")
	}
	if strings.Contains(err.Error(), token) {
		t.Errorf("error contains the API token: %v", err)
	}
	if !strings.Contains(err.Error(), "/eod/AAPL.US") || !strings.Contains(err.Error(), "api_token=REDACTED") {
		t.Errorf("error should still name the path with a redacted token: %v", err)
	}
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		t.Errorf("errors.As(*url.Error) = false for %T", err)
	}
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		t.Errorf("errors.As(*net.OpError) = false; the cause is lost: %v", err)
	}
}

func TestClient_Do_ContextDeadlineErrorRedactsToken(t *testing.T) {
	const token = "SECRET-TOKEN-123"
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	c, err := NewClient(token)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	req, err := c.NewGetRequest(ctx, srv.URL+"/eod/AAPL.US?api_token="+token+"&fmt=json", nil)
	if err != nil {
		t.Fatal(err)
	}

	var data []*Ohlcv
	_, err = c.Do(req, &data)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if strings.Contains(err.Error(), token) {
		t.Errorf("error contains the API token: %v", err)
	}
}

func TestClient_NewGetRequest_ParseErrorRedactsToken(t *testing.T) {
	const token = "SECRET-TOKEN-123"
	c, err := NewClient(token)
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.NewGetRequest(context.Background(), "http://[::1/eod/AAPL.US?api_token="+token, nil)
	if err == nil {
		t.Fatal("expected a URL parse error")
	}
	if strings.Contains(err.Error(), token) {
		t.Errorf("error contains the API token: %v", err)
	}
}

func TestClient_Do_ResponseRequestURLRedactsToken(t *testing.T) {
	const token = "SECRET-TOKEN-123"
	cases := []struct {
		name   string
		status int
	}{
		{name: "success", status: http.StatusOK},
		{name: "api_error", status: http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.Query().Get("api_token"); got != token {
					t.Errorf("server got api_token %q, want the real token on the wire", got)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(`[]`))
			}))
			defer srv.Close()

			c, err := NewClient(token)
			if err != nil {
				t.Fatal(err)
			}
			if err := c.setBaseUrl(srv.URL); err != nil {
				t.Fatal(err)
			}

			_, resp, _ := c.ExchangesService.GetExchanges(context.Background())
			if resp == nil || resp.Request == nil {
				t.Fatal("expected a response with its request")
			}
			got := resp.Request.URL.String()
			if strings.Contains(got, token) {
				t.Errorf("resp.Request.URL contains the API token: %s", got)
			}
			if resp.Request.URL.Path != "/exchanges-list/" || resp.Request.URL.Query().Get("api_token") != "REDACTED" {
				t.Errorf("resp.Request.URL = %s, want the same path with api_token=REDACTED", got)
			}
		})
	}
}

func TestNewClient_DefaultTimeout(t *testing.T) {
	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.client.HTTPClient.Timeout; got != DefaultTimeout || got <= 0 {
		t.Errorf("HTTPClient.Timeout = %v, want DefaultTimeout (%v), which must be positive", got, DefaultTimeout)
	}
}

func TestSetTimeout(t *testing.T) {
	cases := []struct {
		name    string
		timeout time.Duration
		wantErr bool
	}{
		{name: "positive", timeout: 5 * time.Second},
		{name: "zero_disables", timeout: 0},
		{name: "negative", timeout: -time.Second, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := NewClient("test-token", SetTimeout(tc.timeout))
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := c.client.HTTPClient.Timeout; got != tc.timeout {
				t.Errorf("HTTPClient.Timeout = %v, want %v", got, tc.timeout)
			}
		})
	}
}

func TestClient_Do_TimesOutOnStalledServer(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	c, err := NewClient("test-token", SetTimeout(200*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.setBaseUrl(srv.URL); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		_, _, err := c.ExchangesService.GetExchanges(context.Background())
		done <- err
	}()

	select {
	case err := <-done:
		var netErr net.Error
		if !errors.As(err, &netErr) || !netErr.Timeout() {
			t.Fatalf("err = %v, want a net.Error with Timeout() true", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("call did not return; the request has no timeout")
	}
}

func TestClient_RetryBackoff(t *testing.T) {
	for _, tc := range []struct {
		name, retryAfter string
		status           int
		min, max         time.Duration
	}{
		{"rate limited with header", "3", http.StatusTooManyRequests, 3 * time.Second, 0},
		{"service unavailable with header", "3", http.StatusServiceUnavailable, 3 * time.Second, 0},
		{"rate limited without header", "", http.StatusTooManyRequests, 50 * time.Millisecond, 2 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			hits := make(chan time.Time, 3)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				hits <- time.Now()
				if len(hits) == 1 {
					if tc.retryAfter != "" {
						w.Header().Set("Retry-After", tc.retryAfter)
					}
					w.WriteHeader(tc.status)
					return
				}
				_, _ = w.Write([]byte(`[]`))
			}))
			defer srv.Close()
			c, err := NewClient("test-token")
			if err != nil {
				t.Fatal(err)
			}
			if err := c.setBaseUrl(srv.URL); err != nil {
				t.Fatal(err)
			}
			c.client.RetryWaitMin = 50 * time.Millisecond
			c.client.RetryWaitMax = 100 * time.Millisecond
			if _, _, err := c.ExchangesService.GetExchanges(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got := len(hits); got != 2 {
				t.Fatalf("got %d requests, want 2", got)
			}
			first, second := <-hits, <-hits
			if gap := second.Sub(first); gap < tc.min || tc.max > 0 && gap > tc.max {
				t.Errorf("retry delay %v outside expected bounds (minimum %v, maximum %v)", gap, tc.min, tc.max)
			}
		})
	}
}

func TestRetryBackoffFallbackBounds(t *testing.T) {
	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	minDelay, maxDelay := 25*time.Millisecond, 35*time.Millisecond
	for attempt := 0; attempt < c.client.RetryMax; attempt++ {
		retry := time.Duration(attempt + 1)
		lower, upper := minDelay*retry, maxDelay*retry
		if got := c.client.Backoff(minDelay, maxDelay, attempt, nil); got < lower || got > upper {
			t.Errorf("retry %d: delay %v outside %v to %v", retry, got, lower, upper)
		}
	}
}

func TestRetryBackoffCapsServerDelay(t *testing.T) {
	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, header string
		status       int
	}{
		{"seconds", "3600", http.StatusTooManyRequests},
		{"HTTP date", time.Now().Add(time.Hour).UTC().Format(http.TimeFormat), http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := &http.Response{
				StatusCode: tc.status,
				Header:     http.Header{"Retry-After": {tc.header}},
			}
			// Check the delay through the client's configured callback without sleeping.
			got := c.client.Backoff(c.client.RetryWaitMin, c.client.RetryWaitMax, 0, resp)
			if want := 60 * time.Second; got != want {
				t.Errorf("retry delay = %v, want %v", got, want)
			}
		})
	}
}
