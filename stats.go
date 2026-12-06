// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

// Package lpstats provides mathematical and statistical utilities for Go.
//
// Generic numeric functions accept integers, floating-point values, or both,
// depending on the function's type constraint. [Number] includes named types
// with a supported underlying type, but excludes uintptr and complex types.
//
// # Basic math
//
// [Abs] returns an absolute value, [Sign] reports the sign of a number, and
// [Square] returns its square as float64.
//
// # Aggregation and statistics
//
// [Sum], [ArithmeticMean], and [Variance] operate on slices and return zero
// and an error for nil or empty input. They compute in float64, so large
// integers may lose precision. [Variance] computes population variance.
//
// [ExpectedValueU] and [VarianceU] describe a continuous uniform distribution
// between two endpoints. [VarianceN] gives the variance of a fair n-sided die.
//
// # Comparisons
//
// [EqualS] returns an error unless two non-nil slices of signed integers have
// the same elements in order. [NearEqual] compares floating-point values with
// an inclusive absolute tolerance. [NearEqualFloatPtr] and [EqualStrPtr] treat
// two nil pointers as equal. [EqualStrMaps] treats nil and empty maps as equal.
//
// # Pointer and string utilities
//
// [PtrFloat] and [PtrStr] return pointers to copies of values. [CopyFloatPtr]
// and [CopyStrPtr] preserve nil and otherwise copy the value into independent
// storage. [FmtFloatPtr] formats a floating-point value through a pointer and
// clamps the requested precision to 0–10 decimal places.
//
// [CountArgs] reports the highest one-based argument position consumed by a
// fmt format string, or zero if none are consumed. It accounts for explicit
// indexes and * width or precision, and returns an error for detected syntax
// errors without validating argument types.
package lpstats
