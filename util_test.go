// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats_test

// Import packages
import (
	"math"    // Import the math package for absolute differences and non-finite values.
	"testing" // Import the testing package for test helpers and assertions.

	"github.com/thorsphere/lpstats" // Import the lpstats package for numeric constraints.
)

// These constants configure the shared numeric and slice tests.
const (
	maxDiff float64 = 0.01 // The inclusive absolute tolerance for floating-point results.
	sLen    int     = 10   // The number of elements in the slice comparison fixtures.
)

// testi reports a test failure if f returns a value other than w for a.
func testi[T lpstats.Number](t *testing.T, a T, w int64, f func(T) int64) {
	// Attribute failures to the caller.
	t.Helper()
	// Check the result against the expected value.
	if got := f(a); got != w {
		// Report the input and both values.
		t.Errorf("f(%v) = %d; want %d", a, got, w)
	}
}

// testf reports a test failure if the result of f for a differs from w by more than maxDiff or is NaN.
func testf[T lpstats.Number](t *testing.T, a T, w float64, f func(T) float64) {
	// Attribute failures to the caller.
	t.Helper()
	// Check the result against the expected value.
	if got := f(a); !matchesFloat(got, w) {
		// Report the input, values, and tolerance.
		t.Errorf("f(%v) = %g; want %g (absolute tolerance %g)", a, got, w, maxDiff)
	}
}

// testf2 reports a test failure if the result of f for a and b differs from w by more than maxDiff or is NaN.
func testf2[T lpstats.Number](t *testing.T, a, b T, w float64, f func(T, T) float64) {
	// Attribute failures to the caller.
	t.Helper()
	// Check the result against the expected value.
	if got := f(a, b); !matchesFloat(got, w) {
		// Report the inputs, values, and tolerance.
		t.Errorf("f(%v, %v) = %g; want %g (absolute tolerance %g)", a, b, got, w, maxDiff)
	}
}

// testfa returns the error from f for a and reports a test failure if the result
// differs from w by more than maxDiff or is NaN, even if f returns an error.
func testfa[T lpstats.Number](t *testing.T, a []T, w float64, f func([]T) (float64, error)) error {
	// Attribute failures to the caller.
	t.Helper()
	// Capture both the result and the error for independent checks.
	got, err := f(a)
	// Check the result even when an error is expected.
	if !matchesFloat(got, w) {
		// Report the input, values, and tolerance.
		t.Errorf("f(%#v) = %g; want %g (absolute tolerance %g)", a, got, w, maxDiff)
	}
	// Let the caller check the error.
	return err
}

// testfb reports a test failure if f returns a value other than w for a, b, and maxDiff.
func testfb[T lpstats.Floating](t *testing.T, a, b *T, w bool, f func(*T, *T, T) bool) {
	// Attribute failures to the caller.
	t.Helper()
	// Check the result using the shared absolute tolerance.
	if got := f(a, b, T(maxDiff)); got != w {
		// Report both boolean values directly.
		t.Errorf("f(a, b, %g) = %t; want %t", maxDiff, got, w)
	}
}

// matchesFloat reports whether got and want are equal or within maxDiff of each other.
// It accepts matching infinities and rejects NaN.
func matchesFloat(got, want float64) bool {
	// Use the standard library so these assertions do not depend on lpstats.NearEqual or lpstats.Abs.
	return got == want || math.Abs(got-want) <= maxDiff
}

// TestMatchesFloat verifies the assertion tolerance and handling of non-finite values.
func TestMatchesFloat(t *testing.T) {
	// Include both sides of the tolerance boundary and non-finite values.
	tests := []struct {
		name string  // The subtest name.
		got  float64 // The actual floating-point result.
		want float64 // The expected floating-point result.
		ok   bool    // Whether the assertion should accept the result.
	}{
		{name: "exact tolerance", got: -maxDiff, want: 0, ok: true},
		{name: "outside tolerance", got: math.Nextafter(maxDiff, math.Inf(1)), want: 0, ok: false},
		{name: "matching infinities", got: math.Inf(1), want: math.Inf(1), ok: true},
		{name: "opposite infinities", got: math.Inf(1), want: math.Inf(-1), ok: false},
		{name: "NaN is never equal", got: math.NaN(), want: math.NaN(), ok: false},
	}
	// Run each comparison as a named subtest.
	for _, tt := range tests {
		// Check the predicate directly so a broken assertion cannot mask its own failure.
		t.Run(tt.name, func(t *testing.T) {
			// Compare the assertion outcome with the expected boolean.
			if got := matchesFloat(tt.got, tt.want); got != tt.ok {
				// Report the inputs and both boolean values.
				t.Errorf("matchesFloat(%g, %g) = %t; want %t", tt.got, tt.want, got, tt.ok)
			}
		})
	}
}
