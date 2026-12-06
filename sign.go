// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats

// Sign returns -1 if a is negative, 0 if a is zero, and +1 if a is positive.
// For floating-point inputs, both zeros return positive zero, infinities
// return -1 or +1 according to their sign, and NaN returns +1.
func Sign[T Signed](a T) T {
	// Treat both floating-point zeros as equal to zero.
	if a == 0 {
		// Return zero without preserving the input's sign bit.
		return 0
	}
	// Check whether a is negative, including negative infinity.
	if a < 0 {
		// Return the negative sign.
		return -1
	}
	// Return the positive sign for positive inputs and unordered NaN.
	return 1
}
