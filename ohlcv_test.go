package eodhd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestOhlcvParams_BuildPath(t *testing.T) {
	p := &OhlcvParams{
		ApiToken:    "test-token",
		Format:      GetFormatCsv(),
		FromTime:    GetPtrTime(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)),
		Symbol:      "AAPL",
		CountryCode: "US",
	}

	u, _ := url.Parse("https://eodhd.com/api")
	expected := "https://eodhd.com/api/eod/AAPL.US?api_token=test-token&fmt=csv&from=2024-01-01"

	result, err := p.BuildPath(u)
	if err != nil {
		t.Error(err)
	}

	if expected != result {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestOhlcvParams_BuildPathWithDateRange(t *testing.T) {
	p := &OhlcvParams{
		ApiToken:    "test-token",
		Format:      GetFormatCsv(),
		FromTime:    GetPtrTime(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)),
		ToTime:      GetPtrTime(time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC)),
		Symbol:      "AAPL",
		CountryCode: "US",
	}

	u, _ := url.Parse("https://eodhd.com/api")
	expected := "https://eodhd.com/api/eod/AAPL.US?api_token=test-token&fmt=csv&from=2024-01-01&to=2024-01-31"

	result, err := p.BuildPath(u)
	if err != nil {
		t.Fatal(err)
	}

	if expected != result {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestOhlcv_ParseDate(t *testing.T) {
	o := &Ohlcv{Date: "2024-01-15"}
	if err := o.ParseDate(); err != nil {
		t.Fatal(err)
	}
	if o.DateParsed == nil || o.DateParsed.Year() != 2024 || o.DateParsed.Month() != time.January || o.DateParsed.Day() != 15 {
		t.Fatalf("unexpected DateParsed: %v", o.DateParsed)
	}

	bad := &Ohlcv{Date: "not-a-date"}
	if err := bad.ParseDate(); err == nil {
		t.Error("expected error for invalid date")
	}
}

func TestOhlcvService_GetOhlcv(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(RateLimitHeader, "1000")
		_, _ = w.Write([]byte(`[{"date":"2024-01-02","open":100,"high":105,"low":99,"close":104,"adjusted_close":104,"volume":1000}]`))
	}))
	defer srv.Close()

	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.setBaseUrl(srv.URL); err != nil {
		t.Fatal(err)
	}

	items, resp, err := c.OhlcvService.GetOhlcv(context.Background(), "AAPL", GetPtrString("US"), GetFormatJson(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp == nil || len(items) != 1 || items[0].Date != "2024-01-02" {
		t.Fatalf("unexpected ohlcv result: %+v", items)
	}
}
