// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats_test

// Import packages
import (
	"math"    // Import the math package for floating-point and integer boundary values.
	"testing" // Import the testing package for subtests and assertions.

	"github.com/thorsphere/lpstats" // Import the lpstats package for Abs.
)

// TestAbsFloat verifies exact magnitudes and preservation of signed zeros and NaN.
func TestAbsFloat(t *testing.T) {
	// Construct a zero with its sign bit set.
	negativeZero := math.Copysign(0, -1)
	// Use a negative NaN to detect accidental sign or payload changes.
	nan := math.Float64frombits(0xfff8000000000042)
	// Cover finite values, both zero signs, infinities, and NaN.
	tests := []struct {
		name string  // The subtest name.
		a    float64 // The input to Abs.
		want float64 // The expected result.
	}{
		{name: "positive", a: 10.5, want: 10.5},
		{name: "negative", a: -10.5, want: 10.5},
		{name: "negative subnormal", a: -math.SmallestNonzeroFloat64, want: math.SmallestNonzeroFloat64},
		{name: "positive zero", a: 0, want: 0},
		{name: "negative zero", a: negativeZero, want: negativeZero},
		{name: "positive infinity", a: math.Inf(1), want: math.Inf(1)},
		{name: "negative infinity", a: math.Inf(-1), want: math.Inf(1)},
		{name: "NaN", a: nan, want: nan},
	}
	// Run each input as a named subtest.
	for _, tt := range tests {
		// Isolate failures by input class.
		t.Run(tt.name, func(t *testing.T) {
			// Compare bits so the assertion distinguishes zero signs and NaN payloads.
			if got := lpstats.Abs(tt.a); math.Float64bits(got) != math.Float64bits(tt.want) {
				// Report both values and their bit patterns.
				t.Errorf("Abs(%g) = %g (%#016x); want %g (%#016x)", tt.a, got, math.Float64bits(got), tt.want, math.Float64bits(tt.want))
			}
		})
	}
}

// TestAbsSignedInteger verifies exact magnitudes and the signed minimum fallback.
func TestAbsSignedInteger(t *testing.T) {
	// Include the minimum and its nearest representable neighbor.
	tests := []struct {
		name string // The subtest name.
		a    int64  // The input to Abs.
		want int64  // The expected result.
	}{
		{name: "positive", a: 10, want: 10},
		{name: "zero", a: 0, want: 0},
		{name: "negative", a: -10, want: 10},
		{name: "minimum", a: math.MinInt64, want: math.MinInt64},
		{name: "next above minimum", a: math.MinInt64 + 1, want: math.MaxInt64},
	}
	// Run each input as a named subtest.
	for _, tt := range tests {
		// Isolate failures by input class.
		t.Run(tt.name, func(t *testing.T) {
			// Compare exact integers to detect rounding and overflow regressions.
			if got := lpstats.Abs(tt.a); got != tt.want {
				// Report the input and both results.
				t.Errorf("Abs(%d) = %d; want %d", tt.a, got, tt.want)
			}
		})
	}
}

// TestAbsUnsignedInteger verifies that Abs preserves a named unsigned type and its value.
func TestAbsUnsignedInteger(t *testing.T) {
	// unsigned represents a named type with a supported unsigned underlying type.
	type unsigned uint64
	// Use a value that cannot be represented exactly as a float64.
	const a unsigned = math.MaxUint64
	// Require the result to retain both the named type and the exact value.
	if got := lpstats.Abs(a); got != a {
		// Report a change to the unsigned input.
		t.Errorf("Abs(%d) = %d; want %d", a, got, a)
	}
}
