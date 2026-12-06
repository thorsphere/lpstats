# lpstats

[![PkgGoDev](https://pkg.go.dev/badge/mod/github.com/thorsphere/lpstats)](https://pkg.go.dev/mod/github.com/thorsphere/lpstats)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/thorsphere/lpstats)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/thorsphere/lpstats)
![GitHub Top Language](https://img.shields.io/github/languages/top/thorsphere/lpstats)
[![CodeFactor](https://www.codefactor.io/repository/github/thorsphere/lpstats/badge)](https://www.codefactor.io/repository/github/thorsphere/lpstats)
![OSS Lifecycle](https://img.shields.io/osslifecycle/thorsphere/lpstats)

A lightweight Go package for simple mathematical and statistical calculations. It provides generic functions for computing mean, variance, and other common statistical operations with support for both integer and floating-point types.

---

## Features

- **Simple API**: No configuration required, just function calls
- **Type Flexible**: Support for integer and floating-point types via Go generics
- **Tested**: Comprehensive unit test coverage
- **Minimal Dependencies**: Only depends on the [Go Standard Library](https://pkg.go.dev/std) and [tserr](https://github.com/thorsphere/tserr) for error handling

---

## Installation

Install the package using `go get`:

```bash
go get github.com/thorsphere/lpstats
```

Import in your Go code:

```go
import "github.com/thorsphere/lpstats"
```

---

## Requirements

- Go 1.27 or later, as specified in [`go.mod`](go.mod).

---

## Type Constraints

Most functions use Go generics with type constraints defined in [constraints.go](constraints.go). Named types are accepted when their underlying type satisfies the constraint.

- **`Number`**: Integer and floating-point types, excluding `uintptr` and complex types.\
  Example: `func Abs[T Number](a T) T`

- **`Signed`**: Signed integer and floating-point types.\
  Example: `func Sign[T Signed](a T) T`

- **`Integer`**: The union of `SignedInteger` and `UnsignedInteger`, excluding `uintptr`.

- **`SignedInteger`**: Signed integer types (`int`, `int8`, `int16`, `int32`, `int64`).\
  Example: `func EqualS[T SignedInteger](x, y []T) error`

- **`UnsignedInteger`**: Unsigned integer types (`uint`, `uint8`, `uint16`, `uint32`, `uint64`), excluding `uintptr`.\
  Example: `func VarianceN[T UnsignedInteger](n T) float64`

- **`Float`**: Floating-point types (`float32`, `float64`).\
  Example: `func NearEqual[T Float](a, b, maxDiff T) bool`

**Migrating from the previous major version:** Replace `Sinteger` with `SignedInteger`, `Uinteger` with `UnsignedInteger`, and `Floating` with `Float` in your own generic declarations. The accepted types are unchanged, so ordinary calls to library functions need no changes for these renames.

---

## API Reference

### Math

- **Absolute value**: `Abs()` - returns the absolute value of a number
- **Sign**: `Sign()` - returns the sign of a number
- **Square**: `Square()` - returns the square of a number as `float64`
- **Sum**: `Sum()` - returns the sum of a slice as `float64`

### Statistics

- **Arithmetic mean**: `ArithmeticMean()` - returns the mean of a slice as `float64`
- **Expected value (uniform)**: `ExpectedValueU()` - returns the midpoint of a continuous uniform interval
- **Variance**: `Variance()` - returns the population variance as `float64`, dividing by the number of values, not one less
- **Variance (uniform)**: `VarianceU()` - returns the variance of a continuous uniform interval
- **N-sided die variance**: `VarianceN()` - returns the variance of a fair die with discrete faces numbered 1 through n

`Sum()`, `ArithmeticMean()`, and `Variance()` return zero and an error for nil or empty slices.

### Comparison

- **Equal for slices**: `EqualS()` - returns nil when two non-nil signed integer slices contain the same elements in order, including two empty slices; otherwise returns an error
- **Near equal**: `NearEqual()` - compares the absolute difference against the magnitude of the tolerance, including the boundary
- **Equal for float pointers**: `NearEqualFloatPtr()` - two nil pointers compare equal, and exactly one nil pointer compares unequal; non-nil values use `NearEqual()`
- **Equal for string pointers**: `EqualStrPtr()` - uses the same nil rules and compares the pointed-to strings
- **Equal for string maps**: `EqualStrMaps()` - compares key-value pairs and treats nil and empty maps as equal

### Pointer & String Utilities

- **Pointer to float**: `PtrFloat()` - returns a pointer to an independent copy of a floating-point value
- **Copy float pointer**: `CopyFloatPtr()` - copies the pointed-to value into independent storage; returns nil for nil pointers
- **Format float pointer**: `FmtFloatPtr()` - formats the pointed-to value with 0 to 10 decimal places (clamps the requested precision); returns `"nil"` for nil pointers
- **Pointer to string**: `PtrStr()` - returns a pointer to an independent copy of a string
- **Copy string pointer**: `CopyStrPtr()` - copies the pointed-to string into independent storage; returns nil for nil pointers
- **Count format arguments**: `CountArgs()` - returns the highest one-based argument position consumed by a `fmt` format string: `%[3]d` yields 3, `%*.*f` yields 3, and `%%` yields 0. It returns zero and an error for detected syntax errors but does not validate argument types.

---

## Quick Start

### Example: Calculate Mean and Variance

```go
package main

import (
	"fmt"
	"log"

	"github.com/thorsphere/lpstats"
)

func main() {
	values := []int{1, 2, 3, 4, 5, 6} // A []float64 works here too.
	mean, err := lpstats.ArithmeticMean(values)
	if err != nil {
		log.Fatal(err)
	}
	variance, err := lpstats.Variance(values)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Mean: %.2f, population variance: %.4f\n", mean, variance)
	fmt.Printf("Fair six-sided die variance: %.4f\n", lpstats.VarianceN(uint(6)))
	fmt.Printf("Continuous uniform variance on [1, 6]: %.4f\n", lpstats.VarianceU(1, 6))
}
```

The slice contains each face of a fair six-sided die once, so its population variance matches the die's variance. A continuous uniform distribution on the same interval has a different variance.

---

## Known Limitations

- Functions that calculate in `float64` can lose precision for large integers or overflow on large magnitudes. They are not suitable for exact decimal arithmetic.
- `Sum()`, `ArithmeticMean()`, and `Variance()` take slices, not streams. `Variance()` makes two passes over its input.

---

## Documentation & Resources

- [Go Package Documentation](https://pkg.go.dev/github.com/thorsphere/lpstats) — Complete API reference
- [Open Source Insights](https://deps.dev/go/github.com%2Fthorsphere%2Flpstats) — Dependency analysis

---

## ⚖️ License & Commercial Usage

Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)

This project is publicly available under the [PolyForm Noncommercial License 1.0.0](LICENSE.md) (`PolyForm-Noncommercial-1.0.0`). That license permits noncommercial purposes and certain uses by qualifying organizations. If your intended use is not permitted by the public license, contact thorsphere for a separate license.

### 💼 Commercial Licensing & Inquiries

To purchase a commercial license or discuss custom terms, please reach out directly:

- 📩 **Contact:** business at thorsphere dot com
- 💬 **Response Time:** Usually within a couple of business days.

*Please include your company name and a brief overview of your use case so I can provide the right licensing details.*