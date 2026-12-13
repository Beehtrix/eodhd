// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/go-retryablehttp"
)

// A 200 with a body the library cannot decode still carries a status code and
// rate-limit headers, so Do must return the response with the error (#53).
func TestClient_Do_DecodeFailureKeepsResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<html>maintenance page</html>"))
	}))
	defer srv.Close()

	c, err := NewClient("token", SetPercentOfRateLimit(0))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if err := c.setBaseUrl(srv.URL); err != nil {
		t.Fatalf("setBaseUrl: %v", err)
	}

	req, err := retryablehttp.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/api/ohlcv?fmt=json", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}

	var out map[string]any
	res, err := c.Do(req, &out)
	if err == nil {
		t.Fatal("Do decoded an HTML body as JSON")
	}
	if res == nil {
		t.Fatal("Do returned a nil response, so the status and rate-limit headers are lost")
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
}
