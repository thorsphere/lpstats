// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats_test

// Import packages
import (
	"math"    // Import the math package for non-finite values and rounding tolerance.
	"testing" // Import the testing package for subtests and assertions.

	"github.com/thorsphere/lpstats" // Import the lpstats package for Sum.
)

// TestSumIntegers verifies integer sums and the zero-and-error contract for missing input.
func TestSumIntegers(t *testing.T) {
	// Cover absent input, signed arithmetic, and large integers that round to float64.
	tests := []struct {
		name    string  // The subtest name.
		input   []int64 // The values to sum.
		want    float64 // The expected total.
		wantErr bool    // Whether Sum should return an error.
	}{
		{name: "nil", wantErr: true},
		{name: "empty", input: []int64{}, wantErr: true},
		{name: "mixed signs", input: []int64{4, -7, 2}, want: -1},
		{name: "zero total", input: []int64{4, -4}},
		{name: "integer rounding", input: []int64{1<<53 + 1, -(1 << 53)}, want: 0},
	}
	// Run each case as a named subtest.
	for _, tt := range tests {
		// Check the total and error together for the given input.
		t.Run(tt.name, func(t *testing.T) {
			// Capture both return values, including on failure.
			got, err := lpstats.Sum(tt.input)
			// Require an exact match for these totals and the expected error presence.
			if got != tt.want || (err != nil) != tt.wantErr {
				// Report the input and both return values.
				t.Errorf("Sum(%#v) = (%g, %v); want (%g, error present: %t)", tt.input, got, err, tt.want, tt.wantErr)
			}
		})
	}
}

// TestSumFloats verifies fractional sums and propagation of non-finite values.
func TestSumFloats(t *testing.T) {
	// Cover rounding and non-finite operands without expecting a validation error.
	tests := []struct {
		name  string    // The subtest name.
		input []float64 // The values to sum.
		want  float64   // The expected total, which may be non-finite.
	}{
		{name: "fractional", input: []float64{1.1, 2.1, 3.1, 4.1, 5.1, 6.1}, want: 21.6},
		{name: "infinity", input: []float64{1, math.Inf(1)}, want: math.Inf(1)},
		{name: "opposite infinities", input: []float64{math.Inf(1), math.Inf(-1)}, want: math.NaN()},
		{name: "NaN", input: []float64{math.NaN(), 1}, want: math.NaN()},
	}
	// Run each case as a named subtest.
	for _, tt := range tests {
		// Check the floating-point result for the given input.
		t.Run(tt.name, func(t *testing.T) {
			// Capture the total and error.
			got, err := lpstats.Sum(tt.input)
			// Allow rounding only for finite totals and handle NaN explicitly.
			matches := got == tt.want || math.Abs(got-tt.want) <= 1e-12 || (math.IsNaN(got) && math.IsNaN(tt.want))
			// Require the expected total and no error.
			if !matches || err != nil {
				// Report the input and both return values.
				t.Errorf("Sum(%v) = (%g, %v); want (%g, nil)", tt.input, got, err, tt.want)
			}
		})
	}
}
