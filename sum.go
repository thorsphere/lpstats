// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats

// Import packages
import "github.com/thorsphere/tserr" // Import the tserr package for input validation errors.

// Sum returns the sum of the elements in x as a float64.
// It returns zero and an error if x is nil or empty.
// Each element is converted to float64 before addition, so large integers may lose precision.
func Sum[T Number](x []T) (float64, error) {
	// Reject nil and empty slices.
	if len(x) == 0 {
		// Return zero with a validation error.
		return 0, tserr.Empty("x")
	}
	// Start the float64 total at zero.
	var sum float64
	// Visit the elements in slice order.
	for _, value := range x {
		// Convert each element before adding it to the total.
		sum += float64(value)
	}
	// Return the total without an error.
	return sum, nil
}
