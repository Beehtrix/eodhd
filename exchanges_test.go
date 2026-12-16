package eodhd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestExchangeParams_BuildPath(t *testing.T) {
	e := &ExchangeParams{
		ApiToken: "test-token",
		Format:   formatJson,
	}
	u, _ := url.Parse("https://eodhd.com/api")
	expected := "https://eodhd.com/api/exchanges-list/?api_token=test-token&fmt=json"
	result, _ := e.BuildPath(u)
	if expected != result {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestNewExchangeParams(t *testing.T) {
	p := NewExchangeParams("tok")
	if p.ApiToken != "tok" || p.Format != formatJson {
		t.Errorf("unexpected ExchangeParams: %+v", p)
	}
}

func TestExchangesService_GetExchanges(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(RateLimitHeader, "1000")
		_, _ = w.Write([]byte(`[{"Name":"USA Stocks","Code":"US","Country":"USA","Currency":"USD"}]`))
	}))
	defer srv.Close()

	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.setBaseUrl(srv.URL); err != nil {
		t.Fatal(err)
	}

	exchanges, resp, err := c.ExchangesService.GetExchanges(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp == nil || len(exchanges) != 1 || exchanges[0].Code != "US" {
		t.Fatalf("unexpected exchanges result: %+v", exchanges)
	}
}
