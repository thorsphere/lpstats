// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats

// Number is the constraint for integer and floating-point types, excluding
// uintptr and complex types. It includes named types with a supported underlying type.
type Number interface {
	Integer | Float
}

// Signed is the constraint for signed integer and floating-point types.
type Signed interface {
	Float | SignedInteger
}

// Integer is the constraint for signed and unsigned integer types other than uintptr.
type Integer interface {
	SignedInteger | UnsignedInteger
}

// SignedInteger is the constraint for types with underlying type int, int8, int16,
// int32, or int64.
type SignedInteger interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// UnsignedInteger is the constraint for types with underlying type uint, uint8,
// uint16, uint32, or uint64. It does not include uintptr.
type UnsignedInteger interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// Float is the constraint for types with underlying type float32 or float64.
type Float interface {
	~float32 | ~float64
}
