// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats

// Import packages
import (
	"fmt"  // Import the fmt package to format slice indexes in errors.
	"maps" // Import the maps package to compare map entries.

	"github.com/thorsphere/tserr" // Import the tserr package for comparison errors.
)

// NearEqual reports whether the absolute difference between a and b is at most
// the magnitude of maxDiff. It reports false if the difference or maxDiff is NaN.
func NearEqual[T Float](a, b, maxDiff T) bool {
	// Compare the magnitudes so negative differences and tolerances are accepted.
	return Abs(a-b) <= Abs(maxDiff)
}

// EqualS returns nil if x and y are non-nil signed integer slices with the same
// length and elements in the same order. It returns an error otherwise.
func EqualS[T SignedInteger](x, y []T) error {
	// Reject a nil x even when y is also nil.
	if x == nil {
		// Identify the missing argument.
		return tserr.NotExistent("x")
	}
	// Reject a nil y even when x is empty.
	if y == nil {
		// Identify the missing argument.
		return tserr.NotExistent("y")
	}
	// Check that corresponding indexes exist in both slices.
	if len(x) != len(y) {
		// Report the actual length of y and the expected length from x.
		return tserr.EqualInt(&tserr.EqualIntArgs{Var: "Length of y", Actual: int64(len(y)), Want: int64(len(x))})
	}
	// Compare the slices in index order.
	for i, v := range x {
		// Check the elements at the current index.
		if v != y[i] {
			// Report the first differing index and its values.
			return tserr.EqualInt(&tserr.EqualIntArgs{Var: fmt.Sprintf("y[%d]", i), Actual: int64(y[i]), Want: int64(v)})
		}
	}
	// Report equality, including for two non-nil empty slices.
	return nil
}

// EqualStrMaps reports whether a and b contain the same key-value pairs.
// A nil map is equivalent to an empty map.
func EqualStrMaps(a, b map[string]string) bool {
	// Compare entries, including key presence when a value is empty.
	return maps.Equal(a, b)
}
