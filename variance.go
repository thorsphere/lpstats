// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats

// Import packages
import (
	"github.com/thorsphere/tserr" // Import the tserr package for validation and operation errors.
)

// Variance returns the population variance of x as float64, dividing by len(x).
// It returns zero and an error if x is nil or empty.
func Variance[T Number](x []T) (float64, error) {
	// Reject nil and empty slices.
	if len(x) == 0 {
		// Return zero and a validation error.
		return 0, tserr.Empty("x")
	}
	// Calculate the population mean.
	mean, err := ArithmeticMean(x)
	// Preserve any error from the mean calculation.
	if err != nil {
		// Return zero and include the operation that failed.
		return 0, tserr.Op(&tserr.OpArgs{Op: "ArithmeticMean", Fn: "x", Err: err})
	}
	// Initialize the sum of squared deviations.
	var squaredDeviations float64
	// Accumulate the squared deviation of each value from the mean.
	for _, value := range x {
		// Convert to float64 before subtracting the mean.
		squaredDeviations += Square(float64(value) - mean)
	}
	// Divide by the population size.
	return squaredDeviations / float64(len(x)), nil
}

// VarianceU returns the variance of the continuous uniform distribution between
// a and b as float64. The endpoints may be supplied in either order.
func VarianceU[T Number](a, b T) float64 {
	// Put the endpoints in ascending order.
	if a > b {
		// Swap the endpoints without changing their type.
		a, b = b, a
	}
	// Hold the interval width in the result type.
	var width float64
	// Widen before subtracting if a negative lower endpoint and nonnegative upper endpoint could overflow T.
	if a < 0 && b >= 0 {
		// Subtract the original endpoints in float64.
		width = float64(b) - float64(a)
	} else {
		// Subtract first so close large integers do not round to the same endpoint.
		width = float64(b - a)
	}
	// Divide before multiplying so a representable variance does not overflow while squaring.
	return (width / 12) * width
}

// VarianceN returns the variance of a fair n-sided die as float64.
func VarianceN[T UnsignedInteger](n T) float64 {
	// Apply the variance formula for uniformly distributed faces numbered 1 through n.
	return (Square(n) - 1) / 12
}
