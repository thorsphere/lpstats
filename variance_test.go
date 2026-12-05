// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats_test

// Import packages
import (
	"math"    // Import the math package for floating-point comparisons and limits.
	"testing" // Import the testing package for unit tests.

	"github.com/thorsphere/lpstats" // Import the lpstats package to test its public API.
)

// TestVariance checks the population denominator and the zero-and-error contract.
func TestVariance(t *testing.T) {
	// Define integer-input cases.
	tests := []struct {
		name    string  // The subtest name.
		values  []int   // The input population.
		want    float64 // The expected variance.
		wantErr bool    // Whether the input should be rejected.
	}{
		{name: "nil", wantErr: true},
		{name: "empty", values: []int{}, wantErr: true},
		{name: "singleton", values: []int{5}},
		{name: "constant", values: []int{5, 5, 5}},
		{name: "population", values: []int{1, 2, 3, 4, 5, 6}, want: 35.0 / 12},
	}
	// Run each case independently.
	for _, tt := range tests {
		// Verify the result and the presence or absence of an error.
		t.Run(tt.name, func(t *testing.T) {
			// Calculate the variance of the test population.
			got, err := lpstats.Variance(tt.values)
			// Fail if the error does not match the input contract.
			if (err != nil) != tt.wantErr {
				// Report the unexpected error state.
				t.Fatalf("Variance(%v) error = %v, want error: %t", tt.values, err, tt.wantErr)
			}
			// Check the numeric result even when an error was expected.
			checkVarianceValue(t, got, tt.want)
		})
	}
}

// TestVarianceFloat checks fractional values and non-finite inputs.
func TestVarianceFloat(t *testing.T) {
	// Define floating-point inputs and expected results.
	tests := []struct {
		name   string    // The subtest name.
		values []float64 // The input population.
		want   float64   // The expected variance.
	}{
		{name: "fractional", values: []float64{-0.5, 0, 0.5}, want: 1.0 / 6},
		{name: "NaN", values: []float64{1, math.NaN()}, want: math.NaN()},
		{name: "infinity", values: []float64{1, math.Inf(1)}, want: math.NaN()},
	}
	// Run each case independently.
	for _, tt := range tests {
		// Verify that nonempty floating-point slices are accepted.
		t.Run(tt.name, func(t *testing.T) {
			// Calculate the variance of the test population.
			got, err := lpstats.Variance(tt.values)
			// An error is unexpected for these nonempty slices.
			if err != nil {
				// Report the unexpected error.
				t.Fatalf("Variance(%v) returned an unexpected error: %v", tt.values, err)
			}
			// Check the numeric result or NaN propagation.
			checkVarianceValue(t, got, tt.want)
		})
	}
}

// TestVarianceU checks endpoint order, intermediate overflow, and integer precision.
func TestVarianceU(t *testing.T) {
	// Define cases that exercise different endpoint types.
	tests := []struct {
		name string         // The subtest name.
		run  func() float64 // The variance calculation for the test endpoints.
		want float64        // The expected variance.
	}{
		{name: "ascending", run: func() float64 { return lpstats.VarianceU(10, 20) }, want: 100.0 / 12},
		{name: "descending", run: func() float64 { return lpstats.VarianceU(20.125, 10.125) }, want: 100.0 / 12},
		{name: "equal", run: func() float64 { return lpstats.VarianceU(5, 5) }},
		{name: "signed width wraps", run: func() float64 { return lpstats.VarianceU(int8(127), int8(-128)) }, want: 65025.0 / 12},
		{name: "signed width to zero", run: func() float64 { return lpstats.VarianceU(int8(-128), int8(0)) }, want: 16384.0 / 12},
		{name: "adjacent large integers", run: func() float64 { return lpstats.VarianceU(uint64(math.MaxUint64-1), uint64(math.MaxUint64)) }, want: 1.0 / 12},
		{name: "float32 width overflows", run: func() float64 { return lpstats.VarianceU(-float32(math.MaxFloat32), float32(math.MaxFloat32)) }, want: math.MaxFloat32 * math.MaxFloat32 / 3},
		{name: "float64 square overflows", run: func() float64 { return lpstats.VarianceU(0.0, 2e154) }, want: 1e308 / 3},
	}
	// Run each case independently.
	for _, tt := range tests {
		// Compare the result with the expected uniform variance.
		t.Run(tt.name, func(t *testing.T) {
			// Check the result of the case-specific calculation.
			checkVarianceValue(t, tt.run(), tt.want)
		})
	}
}

// TestVarianceN checks fair dice with one and six sides.
func TestVarianceN(t *testing.T) {
	// Define face counts and their expected variances.
	tests := []struct {
		name  string  // The subtest name.
		sides uint    // The die's face count.
		want  float64 // The expected variance.
	}{
		{name: "one side", sides: 1},
		{name: "six sides", sides: 6, want: 35.0 / 12},
	}
	// Run each case independently.
	for _, tt := range tests {
		// Compare the result with the expected die variance.
		t.Run(tt.name, func(t *testing.T) {
			// Check the variance for this face count.
			checkVarianceValue(t, lpstats.VarianceN(tt.sides), tt.want)
		})
	}
}

// checkVarianceValue reports a variance mismatch, allowing relative rounding error for finite nonzero values.
func checkVarianceValue(t *testing.T, got, want float64) {
	// Attribute failures to the calling test case.
	t.Helper()
	// Accept matching NaNs or a value within the relative tolerance (exact for zero).
	if (math.IsNaN(want) && math.IsNaN(got)) || math.Abs(got-want) <= 1e-14*math.Abs(want) {
		// No mismatch was found.
		return
	}
	// Report the mismatch, including unexpected non-finite values.
	t.Errorf("variance = %g, want %g", got, want)
}
