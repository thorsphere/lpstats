// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats_test

// Import packages
import (
	"math"    // Import the math package for floating-point constants and checks.
	"testing" // Import the testing package for unit tests.

	"github.com/thorsphere/lpstats" // Import the lpstats package to test its public API.
)

// TestSquareFloat64 verifies squares of finite and non-finite float64 inputs.
func TestSquareFloat64(t *testing.T) {
	// Define expected values, including the sign of the result for negative zero.
	tests := []struct {
		name string  // The subtest name.
		x    float64 // The input to Square.
		want float64 // The expected result.
	}{
		{name: "positive", x: 1.5, want: 2.25},
		{name: "negative", x: -1.5, want: 2.25},
		{name: "zero", x: 0, want: 0},
		{name: "negative zero", x: math.Copysign(0, -1), want: 0},
		{name: "overflow", x: math.MaxFloat64, want: math.Inf(1)},
		{name: "positive infinity", x: math.Inf(1), want: math.Inf(1)},
		{name: "negative infinity", x: math.Inf(-1), want: math.Inf(1)},
		{name: "NaN", x: math.NaN(), want: math.NaN()},
	}
	// Check each input independently.
	for _, tt := range tests {
		// Run the named case.
		t.Run(tt.name, func(t *testing.T) {
			// Compute the square of the input.
			got := lpstats.Square(tt.x)
			// Compare NaNs by classification because NaN does not equal itself.
			if math.IsNaN(got) && math.IsNaN(tt.want) {
				// Both values are NaN, so this case passes.
				return
			}
			// Check the value and sign, including the sign of zero.
			if got != tt.want || math.Signbit(got) != math.Signbit(tt.want) {
				// Report the unexpected result.
				t.Errorf("Square(%v) = %v, want %v", tt.x, got, tt.want)
			}
		})
	}
}

// TestSquareInt64 verifies integer squares, including float64 conversion before multiplication.
func TestSquareInt64(t *testing.T) {
	// Include inputs that expose integer overflow and rounding during conversion.
	tests := []struct {
		name string  // The subtest name.
		x    int64   // The input to Square.
		want float64 // The expected result.
	}{
		{name: "positive", x: 5, want: 25},
		{name: "negative", x: -5, want: 25},
		{name: "zero", x: 0, want: 0},
		{name: "minimum int64", x: math.MinInt64, want: 0x1p126},
		{name: "rounding before squaring", x: 1<<53 + 1, want: 0x1p106},
	}
	// Check each input independently.
	for _, tt := range tests {
		// Run the named case.
		t.Run(tt.name, func(t *testing.T) {
			// Check the square against the expected float64 result.
			if got := lpstats.Square(tt.x); got != tt.want {
				// Report the unexpected result.
				t.Errorf("Square(%d) = %g, want %g", tt.x, got, tt.want)
			}
		})
	}
}
