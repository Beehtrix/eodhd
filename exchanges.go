// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"context"
	"github.com/google/go-querystring/query"
	"net/url"
)

// ExchangesService provides access to the EODHD exchanges list endpoint.
type ExchangesService struct {
	c RequestClient
}

// ExchangeParams holds query parameters for the exchanges list endpoint.
type ExchangeParams struct {
	ApiToken string        `url:"api_token"`
	Format   RequestFormat `url:"fmt"`
}

// NewExchangeParams creates ExchangeParams for the given API token using JSON format.
func NewExchangeParams(apiToken string) *ExchangeParams {
	return &ExchangeParams{
		ApiToken: apiToken,
		Format:   formatJson,
	}
}

// GetEncoded encodes the ExchangeParams into a URL query string.
func (e *ExchangeParams) GetEncoded() (string, error) {
	q, err := query.Values(e)
	if err != nil {
		return "", err
	}
	return q.Encode(), nil
}

// BuildPath constructs the full exchanges-list request URL from baseUrl.
func (e *ExchangeParams) BuildPath(baseUrl *url.URL) (string, error) {
	basePath := "exchanges-list/"
	bURLCopy := *baseUrl
	bURL := &bURLCopy
	bURL = bURL.JoinPath(basePath)
	encoded, err := e.GetEncoded()
	if err != nil {
		return "", err
	}
	bURL.RawQuery = encoded
	return bURL.String(), nil
}

// Exchange represents a financial exchange returned by the exchanges list endpoint.
type Exchange struct {
	Name         string `json:"Name"`
	Code         string `json:"Code"`
	OperatingMIC string `json:"OperatingMIC"`
	Country      string `json:"Country"`
	Currency     string `json:"Currency"`
	CountryISO2  string `json:"CountryISO2"`
	CountryISO3  string `json:"CountryISO3"`
}

// NewExchangesService creates a new ExchangesService backed by c.
func NewExchangesService(c RequestClient) *ExchangesService {
	return &ExchangesService{
		c: c,
	}
}

// GetExchanges fetches the list of all supported exchanges from EODHD.
// Cancelling ctx ends the rate-limit wait, the request and any pending retry.
func (e *ExchangesService) GetExchanges(ctx context.Context) ([]*Exchange, *Response, error) {
	exchangeParams := NewExchangeParams(e.c.GetApiToken())
	u, err := exchangeParams.BuildPath(e.c.GetBaseUrl())
	if err != nil {
		return nil, nil, err
	}
	req, err := e.c.NewGetRequest(ctx, u, nil)
	if err != nil {
		return nil, nil, err
	}

	var data []*Exchange
	res, err := e.c.Do(req, &data)
	if err != nil {
		return nil, res, err
	}

	return data, res, nil
}
