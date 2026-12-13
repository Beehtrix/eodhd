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

func TestTickerParams_BuildPath(t *testing.T) {
	p := NewTickerParamsDefault("test-token")
	baseURL, _ := url.Parse("https://eodhd.com/api")
	expected := "https://eodhd.com/api/exchange-symbol-list/US?api_token=test-token&fmt=csv"
	u, _ := p.BuildPath(baseURL)
	if u != expected {
		t.Errorf("expected %s, got %s", expected, u)
	}
}

func TestNewTickerParams(t *testing.T) {
	p := NewTickerParams("tok", "LSE", formatJson)
	if p.ApiToken != "tok" || *p.ExchangeCode != "LSE" || *p.Format != formatJson {
		t.Errorf("unexpected TickerParams: %+v", p)
	}
}

func TestTickerService_GetTickers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(RateLimitHeader, "1000")
		_, _ = w.Write([]byte(`[{"Code":"AAPL","Name":"Apple Inc","Country":"USA","Exchange":"NASDAQ","Currency":"USD","Type":"Common Stock"}]`))
	}))
	defer srv.Close()

	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.setBaseUrl(srv.URL); err != nil {
		t.Fatal(err)
	}

	tickers, resp, err := c.TickerService.GetTickers(context.Background(), "US", GetFormatJson())
	if err != nil {
		t.Fatal(err)
	}
	if resp == nil || len(tickers) != 1 || tickers[0].Code != "AAPL" {
		t.Fatalf("unexpected tickers result: %+v", tickers)
	}
}
