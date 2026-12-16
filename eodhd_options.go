// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"errors"
	"math"
	"time"
)

// ClientOption configures a Client when passed to NewClient.
type ClientOption func(*Client) error

// SetPercentOfRateLimit sets the fraction of the per-minute rate limit used to
// configure the client's limiter, and sets the burst fraction to 1 - maxPercent.
// NewClient returns an error unless maxPercent is in [0, 1]. Zero disables
// client-side rate limiting.
func SetPercentOfRateLimit(maxPercent float64) ClientOption {
	return func(c *Client) error {
		if math.IsNaN(maxPercent) || maxPercent < 0 || maxPercent > 1 {
			return errors.New("max percent must be between 0 and 1 (inclusive)")
		}
		burst := 1 - maxPercent
		c.maxPercentOfLimit = maxPercent
		c.limiterBurst = burst
		return nil
	}
}

// SetTimeout sets the time limit for each HTTP attempt, including reading the
// response body. A request that times out returns an error and is not retried.
// Zero means no limit. NewClient returns an error if timeout is negative.
func SetTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) error {
		if timeout < 0 {
			return errors.New("timeout must not be negative")
		}
		c.client.HTTPClient.Timeout = timeout
		return nil
	}
}
