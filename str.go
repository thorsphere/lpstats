// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpstats

// Import packages
import (
	"fmt"     // Import the fmt package to format error details.
	"strings" // Import the strings package to detect format flags.

	"github.com/thorsphere/tserr" // Import the tserr package for format errors.
)

// PtrStr returns a pointer to a copy of a.
func PtrStr(a string) *string {
	// Return the address of the local copy.
	return &a
}

// CopyStrPtr returns a copy of a pointer to a string.
// It returns nil if p is nil.
func CopyStrPtr(p *string) *string {
	// Return nil if p is nil
	if p == nil {
		return nil
	}
	// Create a new value of type string and copy the value pointed to by p into it
	v := *p
	// Return a pointer to the new value
	return &v
}

// EqualStrPtr returns whether two pointers to strings are equal.
// It returns true if both pointers are nil, or if both pointers are non-nil and the values they point to are equal.
// It returns false if one pointer is nil and the other is not, or if both pointers are non-nil and the values
// they point to are not equal.
func EqualStrPtr(a, b *string) bool {
	// If both pointers are nil, they are considered equal
	if a == nil && b == nil {
		return true
	}
	// If one pointer is nil and the other is not, they are not equal
	if a == nil || b == nil {
		return false
	}
	// If both pointers are non-nil, compare the values they point to
	return *a == *b
}

// CountArgs returns the highest one-based argument position consumed by the
// fmt format string s, or zero if no arguments are consumed. An explicit index
// [n] sets the position of the next argument. A percent verb consumes no
// argument, but each * for width or precision does. CountArgs returns zero and
// an error for detected syntax errors and does not validate argument types.
func CountArgs(s string) (int, error) {
	var (
		n      int // highest one-based argument position consumed so far
		argNum int // zero-based position of the next argument
	)
	// invalid returns an InvalidFormat error for format string s.
	// The detail describes the format problem; format may contain verbs
	// filled by the optional arguments a.
	invalid := func(format string, a ...any) error {
		// Include the full format string and the specific problem in the error.
		return tserr.InvalidFormat(&tserr.InvalidFormatArgs{
			F:      "format string",
			Value:  s,
			Detail: fmt.Sprintf(format, a...),
		})
	}
	// digits scans the decimal field starting at i and returns its value,
	// the next byte position, and whether the field fits fmt's numeric limit.
	digits := func(i int) (int, int, bool) {
		// maxPrefix is the largest value fmt accepts before appending another digit.
		const maxPrefix = 1_000_000
		// Start with an empty field.
		v := 0
		// Consume only ASCII decimal digits.
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			// Reject an oversized prefix before multiplication can overflow.
			if v > maxPrefix {
				// Report the digit that exceeded the limit.
				return 0, i, false
			}
			// Append the current digit.
			v = v*10 + int(s[i]-'0')
			// Advance to the next byte.
			i++
		}
		// Return the field and the first byte after it.
		return v, i, true
	}
	// index parses an explicit argument index [n] starting at s[i] == '['.
	// It returns the one-based index and the position of the byte after ']'.
	index := func(i int) (int, int, error) {
		// Parse the digits after the opening bracket.
		v, j, ok := digits(i + 1)
		// Check for malformed argument index.
		switch {
		case !ok:
			// Reject indexes that fmt cannot parse.
			return 0, 0, invalid("argument index too large at offset %d", i)
		// malformed, because j == i+1 (i.e. no digits), j >= len(s) (i.e. no ']'),
		// or s[j] != ']' (i.e. not the end of the argument index).
		case j == i+1 || j >= len(s) || s[j] != ']':
			// Require at least one digit and a closing bracket.
			return 0, 0, invalid("malformed argument index at offset %d", i)
		// malformed, because v == 0 (i.e. the argument index is 0).
		case v == 0:
			// Explicit indexes are one-based.
			return 0, 0, invalid("argument index 0 at offset %d", i)
		}
		// Return the argument index and the position of the byte after ']'.
		return v, j + 1, nil
	}
	// Iterate over the format string s.
	for i := 0; i < len(s); i++ {
		// Skip non-% characters.
		if s[i] != '%' {
			continue
		}
		// Examine the byte after '%'
		i++
		// If i >= len(s), there is a trailing % without a verb at the end of the format string.
		if i >= len(s) {
			return 0, invalid("trailing '%%' without a verb at offset %d", i-1)
		}
		// A literal %% consumes no argument.
		if s[i] == '%' {
			continue
		}
		// Skip flags.
		for i < len(s) && strings.IndexByte("+-# 0", s[i]) >= 0 {
			// Advance past the current flag.
			i++
		}
		// Explicit argument index before the width, e.g. %[2]d or %[1]*d.
		afterIndex := false // Set when the current directive has a pending index.
		// If the verb starts with an explicit argument index, parse it.
		if i < len(s) && s[i] == '[' {
			// Parse the argument index.
			v, j, e := index(i)
			// Return an error if the argument index is malformed.
			if e != nil {
				// Forward the index error.
				return 0, e
			}
			// The index itself consumes no argument and does not update n;
			// the referenced argument is consumed by the following '*' or by
			// the verb itself, e.g. in %[3]d the verb d consumes the third
			// argument and updates n there.
			// argNum is the zero-based index of the parsed argument, as
			// tracked by fmt.
			// afterIndex is true because the item has an argument index.
			// i is set to the position of the byte after the argument index.
			argNum, afterIndex, i = v-1, true, j
		}
		// Width; a width of * consumes an additional argument.
		if i < len(s) && s[i] == '*' {
			// Update the highest argument index referenced so far.
			n = max(n, argNum+1)
			// Increment argnum.
			argNum++
			// Skip the '*'.
			i++
			// Set afterIndex to false because the item consumes an additional argument.
			afterIndex = false
		} else {
			// Scan the optional literal width.
			_, j, ok := digits(i)
			// Check fmt's numeric limit even though the width consumes no argument.
			if !ok {
				// Report the start of the oversized width.
				return 0, invalid("width too large at offset %d", i)
			}
			// A literal width cannot follow an argument index, as in "%[3]2d".
			if afterIndex && j > i {
				// Report the misplaced width.
				return 0, invalid("width after argument index at offset %d", i)
			}
			// Advance past the width, if any.
			i = j
		}
		// Precision; a precision of * consumes an additional argument.
		// The i+1 < len(s) check mirrors fmt: in "%." the '.' is the verb
		// itself, not the start of a precision.
		if i+1 < len(s) && s[i] == '.' {
			// Skip the '.'.
			i++
			// If the previous item has an argument index, return an error.
			if afterIndex {
				// "%[3].2d": fmt renders %!(BADINDEX).
				return 0, invalid("precision after argument index at offset %d", i)
			}
			// The precision may have its own index, e.g. %.[2]*f.
			if i < len(s) && s[i] == '[' {
				// Parse the argument index.
				v, j, e := index(i)
				// Return an error if the argument index is malformed.
				if e != nil {
					// Forward the index error.
					return 0, e
				}
				// The index itself consumes no argument and does not update n;
				// the referenced argument is consumed by the following '*' or by
				// the verb itself, e.g. in %[3]d the verb d consumes the third
				// argument and updates n there.
				// argNum is the zero-based index of the parsed argument, as
				// tracked by fmt.
				// afterIndex is true because the item has an argument index.
				// i is set to the position of the byte after the argument index.
				argNum, afterIndex, i = v-1, true, j
			}
			// A precision of * consumes an additional argument,
			// e.g. %.*f or %.[2]*f.
			if i < len(s) && s[i] == '*' {
				// Update the highest argument index referenced so far.
				n = max(n, argNum+1)
				// Increment argnum.
				argNum++
				// Skip the '*'.
				i++
				// Set afterIndex to false because the item consumes an additional argument.
				afterIndex = false
			} else {
				// Scan the optional literal precision.
				_, j, ok := digits(i)
				// Check fmt's numeric limit even though the precision consumes no argument.
				if !ok {
					// Report the start of the oversized precision.
					return 0, invalid("precision too large at offset %d", i)
				}
				// Advance past the precision, if any.
				i = j
			}
		}
		// The verb may have its own explicit argument index [n], which
		// appears after the flags, the width and the precision, e.g.
		// %5[3]d, %*[2]d or %.*[3]f. In %5[3]d, the width is 5 and the
		// verb d formats the third argument. In %*[2]d, the width is
		// taken from the first argument and the verb d formats the
		// second argument. In %.*[3]f, the precision is taken from the
		// first argument and the verb f formats the third argument.
		// The index is only parsed if the previous item (the width or
		// the precision) does not already have an index, because fmt
		// parses at most one index per position. If the previous item
		// has an index, the '[' is the verb character itself: fmt
		// renders %[1][2]d as %![(int=1)2]d, i.e. the verb '[' consumes
		// the first argument and "2]d" is literal text.
		// If the format string ends before the verb, e.g. "%5", the
		// check for a missing verb below returns an error.
		if !afterIndex && i < len(s) && s[i] == '[' {
			// Parse the argument index.
			v, j, e := index(i)
			// Return an error if the argument index is malformed.
			if e != nil {
				// Forward the index error.
				return 0, e
			}
			// argNum is the index of the parsed argument, as tracked by fmt.
			// i is set to the position of the byte after the argument index.
			argNum, i = v-1, j
		}
		// If i >= len(s), the format string ended after flags, argument
		// index, width or precision without a verb character.
		if i >= len(s) {
			// "%5" or "%-": fmt renders %!(NOVERB).
			return 0, invalid("missing verb at offset %d", i)
		}
		// The verb character itself; it is skipped by the loop's i++.
		// A verb of % consumes no argument, e.g. the second % in "%5%".
		if s[i] != '%' {
			// Update the highest argument index referenced so far.
			n = max(n, argNum+1)
			// Increment argnum.
			argNum++
		}
	}
	// Return the highest argument position consumed by the format.
	return n, nil
}
