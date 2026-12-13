// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// A client built for a fake server needs to point at it: SetBaseURL is the
// exported way, because setBaseUrl is not reachable from another package.
func TestSetBaseURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{}"))
	}))
	defer srv.Close()

	c, err := NewClient("token", SetBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if got, want := c.GetBaseUrl().String(), srv.URL+"/"; got != want {
		t.Fatalf("base URL = %q, want %q", got, want)
	}

	if _, err := NewClient("token", SetBaseURL("://bad")); err == nil {
		t.Fatal("NewClient accepted a base URL it cannot parse")
	}
}
