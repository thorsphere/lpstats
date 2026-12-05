// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats_test

// Import packages
import (
	"math"    // Import the math package for NaN and infinity test values.
	"testing" // Import the testing package to define and run subtests.

	"github.com/thorsphere/lpstats" // Import the lpstats package to test its public API.
)

// TestNearEqual verifies inclusive absolute tolerance and non-finite values.
func TestNearEqual(t *testing.T) {
	// Use exactly representable fractions for tolerance boundary checks.
	tests := []struct {
		name    string  // The subtest name.
		a       float64 // The first value to compare.
		b       float64 // The second value to compare.
		maxDiff float64 // The tolerance passed to NearEqual.
		want    bool    // The expected comparison result.
	}{
		{name: "equal at zero tolerance", a: 1, b: 1, want: true},
		{name: "inside tolerance", a: 1, b: 1.25, maxDiff: 0.5, want: true},
		{name: "positive boundary", a: 1.25, b: 1, maxDiff: 0.25, want: true},
		{name: "negative boundary", a: 1, b: 1.25, maxDiff: -0.25, want: true},
		{name: "outside negative tolerance", a: 1, b: 1.5, maxDiff: -0.25},
		{name: "NaN operand", a: math.NaN(), b: 1, maxDiff: 1},
		{name: "NaN tolerance", a: 1, b: 1, maxDiff: math.NaN()},
		{name: "same infinity", a: math.Inf(1), b: math.Inf(1), maxDiff: math.Inf(1)},
		{name: "infinite difference with finite tolerance", a: math.Inf(1), b: 1, maxDiff: 1},
		{name: "infinite difference with infinite tolerance", a: math.Inf(1), b: 1, maxDiff: math.Inf(1), want: true},
	}
	// Run each case independently to identify which comparison fails.
	for _, tt := range tests {
		// Compare the result with the expected value.
		t.Run(tt.name, func(t *testing.T) {
			// Check whether the operands are within the tolerance.
			if got := lpstats.NearEqual(tt.a, tt.b, tt.maxDiff); got != tt.want {
				// Report the operands and tolerance for the failed comparison.
				t.Errorf("NearEqual(%v, %v, %v) = %t; want %t", tt.a, tt.b, tt.maxDiff, got, tt.want)
			}
		})
	}
}

// TestEqualS verifies ordered slice equality and rejection of nil slices.
func TestEqualS(t *testing.T) {
	// Distinguish nil slices from non-nil empty slices.
	tests := []struct {
		name    string // The subtest name.
		x       []int  // The expected slice.
		y       []int  // The slice compared with x.
		wantErr bool   // Whether the comparison should return an error.
	}{
		{name: "both nil", wantErr: true},
		{name: "nil first", y: []int{}, wantErr: true},
		{name: "nil second", x: []int{}, wantErr: true},
		{name: "both empty", x: []int{}, y: []int{}},
		{name: "different lengths", x: []int{1, 2}, y: []int{1}, wantErr: true},
		{name: "different values", x: []int{1, 2}, y: []int{1, 3}, wantErr: true},
		{name: "different order", x: []int{1, 2}, y: []int{2, 1}, wantErr: true},
		{name: "equal values", x: []int{-1, 2}, y: []int{-1, 2}},
	}
	// Run each case independently to identify which comparison fails.
	for _, tt := range tests {
		// Compare the error outcome with the expected outcome.
		t.Run(tt.name, func(t *testing.T) {
			// Check whether the comparison returned an error when expected.
			if err := lpstats.EqualS(tt.x, tt.y); (err != nil) != tt.wantErr {
				// Report the error and distinguish nil inputs from empty slices.
				t.Errorf("EqualS(%#v, %#v) = %v; want error: %t", tt.x, tt.y, err, tt.wantErr)
			}
		})
	}
}

// TestEqualStrMaps verifies key-value equality, including nil and empty maps.
func TestEqualStrMaps(t *testing.T) {
	// Include cases that distinguish missing keys from keys with empty values.
	tests := []struct {
		name string            // The subtest name.
		a    map[string]string // The first map to compare.
		b    map[string]string // The second map to compare.
		want bool              // The expected comparison result.
	}{
		{name: "both nil", want: true},
		{name: "both empty", a: map[string]string{}, b: map[string]string{}, want: true},
		{name: "nil and empty", b: map[string]string{}, want: true},
		{name: "nil and nonempty", b: map[string]string{"k1": "v1"}},
		{name: "different lengths", a: map[string]string{"k1": "v1"}, b: map[string]string{"k1": "v1", "k2": "v2"}},
		{name: "different values", a: map[string]string{"k1": "v1"}, b: map[string]string{"k1": "v2"}},
		{name: "different keys with empty values", a: map[string]string{"k1": ""}, b: map[string]string{"k2": ""}},
		{name: "equal entries", a: map[string]string{"k1": "v1", "k2": ""}, b: map[string]string{"k2": "", "k1": "v1"}, want: true},
	}
	// Run each case independently to identify which comparison fails.
	for _, tt := range tests {
		// Check equality in both argument orders.
		t.Run(tt.name, func(t *testing.T) {
			// Check the comparison in the listed order.
			if got := lpstats.EqualStrMaps(tt.a, tt.b); got != tt.want {
				// Report the operands and expected result.
				t.Errorf("EqualStrMaps(%#v, %#v) = %t; want %t", tt.a, tt.b, got, tt.want)
			}
			// Check that reversing the maps does not change the result.
			if got := lpstats.EqualStrMaps(tt.b, tt.a); got != tt.want {
				// Report the reversed operands and expected result.
				t.Errorf("EqualStrMaps(%#v, %#v) = %t; want %t", tt.b, tt.a, got, tt.want)
			}
		})
	}
}
