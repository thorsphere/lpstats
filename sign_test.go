// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats_test

// Import packages
import (
	"math"    // Import the math package for floating-point edge cases and integer limits.
	"testing" // Import the testing package for unit tests.

	"github.com/thorsphere/lpstats" // Import the lpstats package for Sign.
)

// TestSignFloat64 verifies Sign for finite values, signed zeros, infinities, and NaN.
func TestSignFloat64(t *testing.T) {
	// Define sign expectations for ordinary and special floating-point values.
	tests := []struct {
		name string  // The subtest name.
		in   float64 // The input to Sign.
		want float64 // The expected result, including its sign bit.
	}{
		{name: "positive", in: 10, want: 1},
		{name: "negative", in: -10, want: -1},
		{name: "positive zero", in: 0, want: 0},
		{name: "negative zero", in: math.Copysign(0, -1), want: 0},
		{name: "positive infinity", in: math.Inf(1), want: 1},
		{name: "negative infinity", in: math.Inf(-1), want: -1},
		{name: "NaN", in: math.NaN(), want: 1},
	}
	// Check each input independently.
	for _, tt := range tests {
		// Run the case as a named subtest.
		t.Run(tt.name, func(t *testing.T) {
			// Compute the sign of the input.
			got := lpstats.Sign(tt.in)
			// Compare the exact result, distinguishing positive and negative zero.
			if math.Float64bits(got) != math.Float64bits(tt.want) {
				// Report the unexpected result.
				t.Errorf("Sign(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

// TestSignInt64 verifies Sign for zero and the limits of int64.
func TestSignInt64(t *testing.T) {
	// Define sign expectations at the integer limits and at zero.
	tests := []struct {
		name string // The subtest name.
		in   int64  // The input to Sign.
		want int64  // The expected result.
	}{
		{name: "maximum", in: math.MaxInt64, want: 1},
		{name: "zero", in: 0, want: 0},
		{name: "minimum", in: math.MinInt64, want: -1},
	}
	// Check each input independently.
	for _, tt := range tests {
		// Run the case as a named subtest.
		t.Run(tt.name, func(t *testing.T) {
			// Compute the sign of the input.
			got := lpstats.Sign(tt.in)
			// Check the result exactly.
			if got != tt.want {
				// Report the unexpected result.
				t.Errorf("Sign(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
