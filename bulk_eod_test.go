// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestBulkEodParams_BuildPath(t *testing.T) {
	uStr := "https://eodhd.com/api"
	baseURL, _ := url.Parse(uStr)
	p := NewBulkEodParams("test-token", GetPtrString("US"), GetFormatJson())
	u, err := p.BuildPath(baseURL)
	if err != nil {
		t.Error(err)
	}
	expected := "https://eodhd.com/api/eod-bulk-last-day/US?api_token=test-token&fmt=json"
	if expected != u {
		t.Errorf("expected %s, got %s", expected, u)
	}
}

func TestBulkEodService_GetBulkEod(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(RateLimitHeader, "1000")
		_, _ = w.Write([]byte(`[{"code":"AAPL","exchange_short_name":"US","date":"2024-01-02","open":100,"high":105,"low":99,"close":104,"adjusted_close":104,"volume":1000}]`))
	}))
	defer srv.Close()

	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.setBaseUrl(srv.URL); err != nil {
		t.Fatal(err)
	}

	items, resp, err := c.BulkEodService.GetBulkEod(context.Background(), GetPtrString("US"), GetFormatJson())
	if err != nil {
		t.Fatal(err)
	}
	if resp == nil || len(items) != 1 || items[0].Code != "AAPL" {
		t.Fatalf("unexpected bulk eod result: %+v", items)
	}
}

func TestBulkEodService_GetBulkEod_NonIntegerVolume(t *testing.T) {
	cases := []struct {
		name, format, body string
		want               float64
	}{
		{"csv_fractional", "csv", "Code,Ex,Date,Open,High,Low,Close,Adjusted_close,Volume\nBTC-USD,CC,2024-01-02,1,2,3,4,5,1000.5\n", 1000.5},
		{"csv_exponent", "csv", "Code,Ex,Date,Open,High,Low,Close,Adjusted_close,Volume\nBTC-USD,CC,2024-01-02,1,2,3,4,5,1.2E+10\n", 1.2e10},
		{"json_fractional", "json", `[{"code":"BTC-USD","volume":1000.5}]`, 1000.5},
		{"json_exponent", "json", `[{"code":"BTC-USD","volume":1.2e10}]`, 1.2e10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			c, err := NewClient("test-token")
			if err != nil {
				t.Fatal(err)
			}
			if err := c.setBaseUrl(srv.URL); err != nil {
				t.Fatal(err)
			}

			f := RequestFormat(tc.format)
			items, _, err := c.BulkEodService.GetBulkEod(context.Background(), GetPtrString("CC"), &f)
			if err != nil {
				t.Fatalf("decode failed: %v", err)
			}
			if len(items) != 1 {
				t.Fatalf("got %d items, want 1", len(items))
			}
			if items[0].Volume != tc.want {
				t.Fatalf("volume = %v, want %v", items[0].Volume, tc.want)
			}
		})
	}
}
