// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"math"
	"testing"
)

func TestSetPercentOfRateLimit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value float64
		valid bool
	}{
		{"negative", -0.5, false},
		{"zero", 0, true},
		{"NaN", math.NaN(), false},
		{"fraction", 0.5, true},
		{"one", 1, true},
		{"above one", 1.5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewClient("test-token", SetPercentOfRateLimit(tc.value))
			if (err == nil) != tc.valid {
				t.Fatalf("NewClient with rate limit fraction %v: error = %v, want valid=%v", tc.value, err, tc.valid)
			}
		})
	}
}
