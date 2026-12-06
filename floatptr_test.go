// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats_test

// Import packages
import (
	"math"    // Import the math package for non-finite test values.
	"testing" // Import the testing package for subtests and assertions.

	"github.com/thorsphere/lpstats" // Import the lpstats package for floating-point pointer helpers.
)

// TestFmtFloatPtr verifies nil handling, rounding, and precision limits.
func TestFmtFloatPtr(t *testing.T) {
	// Use a named float32 to verify that formatting accepts named float types.
	type reading float32
	// Use an exactly representable value to make the rounding expectations clear.
	p := lpstats.PtrFloat(reading(3.375))
	// Cover ordinary formatting and both clamp limits.
	tests := []struct {
		name string   // The subtest name.
		p    *reading // The pointer to format.
		prec int      // The requested number of decimal places.
		want string   // The expected formatted string.
	}{
		{name: "nil", p: nil, prec: 1, want: "nil"},
		{name: "rounded", p: p, prec: 1, want: "3.4"},
		{name: "negative precision", p: p, prec: -1, want: "3"},
		{name: "maximum precision", p: p, prec: 10, want: "3.3750000000"},
		{name: "above maximum precision", p: p, prec: 11, want: "3.3750000000"},
	}
	// Run each formatting case independently.
	for _, tt := range tests {
		// Check the exact formatted string.
		t.Run(tt.name, func(t *testing.T) {
			// Compare the result with the expected precision and rounding.
			if got := lpstats.FmtFloatPtr(tt.p, tt.prec); got != tt.want {
				// Report the requested precision and both strings.
				t.Errorf("FmtFloatPtr(p, %d) = %q; want %q", tt.prec, got, tt.want)
			}
		})
	}
}

// TestNearEqualFloatPtr verifies nil handling and the value comparison rules.
func TestNearEqualFloatPtr(t *testing.T) {
	// Use distinct storage for equal values and exact differences for tolerance tests.
	a, b, equalA := 1.0, 1.25, 1.0
	// Use non-finite values to distinguish pointer identity from value equality.
	nan, inf := math.NaN(), math.Inf(1)
	// Cover nil combinations, inclusive tolerance, and unordered comparisons.
	tests := []struct {
		name    string   // The subtest name.
		a, b    *float64 // The pointers to compare.
		maxDiff float64  // The supplied absolute tolerance before normalization.
		want    bool     // The expected comparison result.
	}{
		{name: "both nil with NaN tolerance", maxDiff: nan, want: true},
		{name: "left nil", b: &a},
		{name: "right nil", a: &a},
		{name: "same finite value", a: &a, b: &equalA, want: true},
		{name: "exact tolerance", a: &a, b: &b, maxDiff: 0.25, want: true},
		{name: "negative tolerance", a: &b, b: &a, maxDiff: -0.25, want: true},
		{name: "outside tolerance", a: &a, b: &b, maxDiff: 0.125},
		{name: "NaN value", a: &nan, b: &nan, maxDiff: 1},
		{name: "NaN tolerance", a: &a, b: &a, maxDiff: nan},
		{name: "matching infinities", a: &inf, b: &inf, maxDiff: 1},
	}
	// Run each pointer comparison independently.
	for _, tt := range tests {
		// Check the result without going through another comparison helper.
		t.Run(tt.name, func(t *testing.T) {
			// Compare the actual result with the contract for this case.
			if got := lpstats.NearEqualFloatPtr(tt.a, tt.b, tt.maxDiff); got != tt.want {
				// Report the tolerance and both boolean values.
				t.Errorf("NearEqualFloatPtr(a, b, %g) = %t; want %t", tt.maxDiff, got, tt.want)
			}
		})
	}
}

// TestPtrFloat verifies that the pointer stores a copy of the supplied value.
func TestPtrFloat(t *testing.T) {
	// Supply a float32 value with a known initial value.
	value := float32(3.25)
	// Capture the pointer before changing the input.
	p := lpstats.PtrFloat(value)
	// Change the source to expose any aliasing.
	value = 4.5
	// Reject a nil result before dereferencing it.
	if p == nil {
		// Stop because there is no pointed-to value to check.
		t.Fatal("PtrFloat returned nil")
	}
	// Verify that the source change did not affect the result.
	if got := *p; got != 3.25 {
		// Report the original value and the observed result.
		t.Errorf("*PtrFloat(3.25) = %g after source changed to %g; want 3.25", got, value)
	}
}

// TestCopyFloatPtr verifies nil preservation and independent storage.
func TestCopyFloatPtr(t *testing.T) {
	// Check that a nil input stays nil.
	if got := lpstats.CopyFloatPtr[float64](nil); got != nil {
		// Report the unexpected non-nil pointer.
		t.Errorf("CopyFloatPtr(nil) = %p; want nil", got)
	}
	// Set up a source value that can be compared after the copy is modified.
	const want = 3.25
	// Give the input its own storage.
	source := float64(want)
	// Copy the pointed-to value.
	copied := lpstats.CopyFloatPtr(&source)
	// Reject a nil result before dereferencing it.
	if copied == nil {
		// Stop because the copy cannot be inspected or modified.
		t.Fatal("CopyFloatPtr returned nil for a non-nil input")
	}
	// Verify that the initial value was copied.
	if *copied != want {
		// Report the copied value and the expected value.
		t.Errorf("*CopyFloatPtr(&source) = %g; want %g", *copied, want)
	}
	// Modify the copy to expose any aliasing.
	*copied = 4.5
	// Check that modifying the copy did not change the input.
	if source != want {
		// Report the source value after modifying the copy.
		t.Errorf("source after modifying copy = %g; want %g", source, want)
	}
}
