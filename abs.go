// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats

// Abs returns the absolute value of a. The minimum value of a signed integer
// type is returned unchanged because its magnitude cannot be represented in T.
// For floating-point inputs, Abs maps either infinity to positive infinity and
// returns NaN and signed zeros unchanged.
func Abs[T Number](a T) T {
	// Only values that compare less than zero need negation.
	if a < 0 {
		// Negate in T so the operation preserves the input type.
		return -a
	}
	// Return all other values unchanged, including negative zero and NaN.
	return a
}
