// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats

// Import packages
import (
	"fmt" // Import the fmt package for fixed-point formatting.
)

// maxPrecision is the maximum number of decimal places used by FmtFloatPtr.
const maxPrecision = 10

// FmtFloatPtr returns "nil" if a is nil. Otherwise it formats *a with the
// fmt %f verb and prec decimal places, with prec clamped to [0, 10].
func FmtFloatPtr[T Float](a *T, prec int) string {
	// Check for nil before dereferencing a.
	if a == nil {
		// Represent an absent value explicitly.
		return "nil"
	}
	// Limit the number of decimal places to the supported range.
	prec = min(max(prec, 0), maxPrecision)
	// Format the pointed-to value without converting its type.
	return fmt.Sprintf("%.*f", prec, *a)
}

// NearEqualFloatPtr reports whether a and b are both nil or both non-nil and
// their values satisfy NearEqual. For non-nil pointers, the comparison uses
// the magnitude of maxDiff and reports false if the difference or maxDiff is NaN.
func NearEqualFloatPtr[T Float](a, b *T, maxDiff T) bool {
	// Handle nil pointers before comparing values.
	if a == nil || b == nil {
		// With at least one nil pointer, equality requires both to be nil.
		return a == b
	}
	// Apply the same tolerance rules as the value comparison.
	return NearEqual(*a, *b, maxDiff)
}

// PtrFloat returns a pointer to an independent copy of a.
func PtrFloat[T Float](a T) *T {
	// Return the address of the by-value parameter.
	return &a
}

// CopyFloatPtr returns nil if p is nil; otherwise it returns a pointer to an
// independent copy of *p.
func CopyFloatPtr[T Float](p *T) *T {
	// Check for nil before dereferencing p.
	if p == nil {
		// Preserve an absent value.
		return nil
	}
	// Copy the pointed-to value into independent storage.
	return PtrFloat(*p)
}
