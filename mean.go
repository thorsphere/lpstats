// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats

// Import packages
import "math" // Import the math package to detect an infinite endpoint sum.

// ArithmeticMean returns the arithmetic mean of the elements in x as float64.
// It returns zero and an error if x is nil or empty. The sum is computed in
// float64 before division, so large integers may lose precision and the sum may overflow.
func ArithmeticMean[T Number](x []T) (float64, error) {
	// Sum the elements and let Sum validate the input.
	sum, err := Sum(x)
	// Do not divide when the input is invalid.
	if err != nil {
		// Forward the validation error unchanged.
		return 0, err
	}
	// Divide the total by the number of elements.
	return sum / float64(len(x)), nil
}

// ExpectedValueU returns the midpoint of a and b as float64, which is the
// expected value of the continuous uniform distribution between finite endpoints.
// The endpoints may be supplied in either order.
func ExpectedValueU[T Number](a, b T) float64 {
	// Convert both endpoints before arithmetic to avoid overflow in the input type.
	x, y := float64(a), float64(b)
	// Add before scaling so subnormal endpoints are not rounded separately.
	sum := x + y
	// Handle sums that overflow or involve an infinite endpoint.
	if math.IsInf(sum, 0) {
		// Halve first to avoid finite overflow while preserving infinite endpoints.
		return x/2 + y/2
	}
	// Divide the sum to obtain the midpoint.
	return sum / 2
}
