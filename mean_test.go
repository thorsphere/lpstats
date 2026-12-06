// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats_test

// Import packages
import (
	"math"    // Import the math package for extreme and non-finite test values.
	"testing" // Import the testing package for subtests and assertions.

	"github.com/thorsphere/lpstats" // Import the lpstats package for the public mean functions.
)

// TestArithmeticMean checks sample means and the result for invalid or non-finite inputs.
func TestArithmeticMean(t *testing.T) {
	// Use exactly representable results to check both values and the zero returned on error.
	tests := []struct {
		name    string    // The subtest name.
		values  []float64 // The sample values.
		want    float64   // The expected mean, or zero for invalid input.
		wantErr bool      // Whether an error is expected.
	}{
		{name: "nil", wantErr: true},
		{name: "empty", values: []float64{}, wantErr: true},
		{name: "singleton", values: []float64{-2.5}, want: -2.5},
		{name: "fractional", values: []float64{-1.5, 1, 2.75}, want: 0.75},
		{name: "infinite", values: []float64{1, math.Inf(1)}, want: math.Inf(1)},
		{name: "NaN", values: []float64{1, math.NaN()}, want: math.NaN()},
	}
	// Run each input as a named subtest.
	for _, tt := range tests {
		// Check the error independently of the numeric result.
		t.Run(tt.name, func(t *testing.T) {
			// Compute the mean through the public API.
			got, err := lpstats.ArithmeticMean(tt.values)
			// Verify the expected error status.
			if (err != nil) != tt.wantErr {
				// Report the unexpected error status.
				t.Errorf("ArithmeticMean(%#v) error = %v; want error: %t", tt.values, err, tt.wantErr)
			}
			// Compare exactly, allowing NaN only when expected.
			if got != tt.want && !(math.IsNaN(got) && math.IsNaN(tt.want)) {
				// Report the unexpected mean.
				t.Errorf("ArithmeticMean(%#v) = %g; want %g", tt.values, got, tt.want)
			}
		})
	}
}

// TestArithmeticMeanIntegers checks that integer input can yield a fractional mean.
func TestArithmeticMeanIntegers(t *testing.T) {
	// Choose an integer sample whose mean is not an integer.
	values := []int{1, 2, 3, 4}
	// Compute the mean without converting the input slice.
	got, err := lpstats.ArithmeticMean(values)
	// Verify that the result was not truncated.
	if got != 2.5 || err != nil {
		// Report both the value and error.
		t.Errorf("ArithmeticMean(%v) = (%g, %v); want (2.5, nil)", values, got, err)
	}
}

// TestExpectedValueU checks uniform midpoints, including floating-point edge cases.
func TestExpectedValueU(t *testing.T) {
	// Include cases that distinguish adding first from halving first.
	tests := []struct {
		name string  // The subtest name.
		a    float64 // The first endpoint.
		b    float64 // The second endpoint.
		want float64 // The expected midpoint.
	}{
		{name: "fractional", a: 10.25, b: 20.5, want: 15.375},
		{name: "reversed", a: 20.5, b: 10.25, want: 15.375},
		{name: "large positive", a: math.MaxFloat64, b: math.MaxFloat64 / 2, want: 0x1.7ffffffffffffp+1023},
		{name: "large negative", a: -math.MaxFloat64, b: -math.MaxFloat64, want: -math.MaxFloat64},
		{name: "opposite finite", a: -math.MaxFloat64, b: math.MaxFloat64, want: 0},
		{name: "smallest subnormal", a: math.SmallestNonzeroFloat64, b: math.SmallestNonzeroFloat64, want: math.SmallestNonzeroFloat64},
		{name: "infinite endpoint", a: math.Inf(1), b: 1, want: math.Inf(1)},
		{name: "opposite infinities", a: math.Inf(-1), b: math.Inf(1), want: math.NaN()},
		{name: "NaN endpoint", a: math.NaN(), b: 1, want: math.NaN()},
	}
	// Run each endpoint pair as a named subtest.
	for _, tt := range tests {
		// Use exact comparisons to catch subnormal rounding and unexpected infinities.
		t.Run(tt.name, func(t *testing.T) {
			// Compute the midpoint through the public API.
			got := lpstats.ExpectedValueU(tt.a, tt.b)
			// Accept NaN only when expected.
			if got != tt.want && !(math.IsNaN(got) && math.IsNaN(tt.want)) {
				// Report the endpoints and both results.
				t.Errorf("ExpectedValueU(%g, %g) = %g; want %g", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// TestExpectedValueUIntegers checks that integer endpoints can yield a fractional midpoint.
func TestExpectedValueUIntegers(t *testing.T) {
	// Verify that the midpoint of two integers is not truncated.
	if got := lpstats.ExpectedValueU(10, 21); got != 15.5 {
		// Report the unexpected midpoint.
		t.Errorf("ExpectedValueU(10, 21) = %g; want 15.5", got)
	}
}
