// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats

// Square returns the square of x as a float64. Large integers may lose
// precision before squaring, and the result may overflow to positive infinity.
func Square[T Number](x T) float64 {
	// Convert before multiplying so integer inputs cannot overflow in their original type.
	y := float64(x)
	// Return the square in float64 arithmetic.
	return y * y
}
