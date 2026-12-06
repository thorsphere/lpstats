# Engineering & AI Collaboration Guidelines

These instructions apply throughout the repository. `lpstats` is developed with AI assistance and mandatory human review. Prioritize API compatibility, numerical correctness, and regression coverage.

---

## Architecture and Scope

`github.com/thorsphere/lpstats` is a single Go library package for generic math and statistics, with comparison, pointer, and formatting helpers. See [`stats.go`](stats.go) for the package overview and [`README.md`](README.md) for usage examples.

| Files | Responsibility |
| --- | --- |
| `constraints.go` | Generic numeric type constraints |
| `abs.go`, `sign.go`, `square.go`, `sum.go` | Basic numeric operations and aggregation |
| `mean.go`, `variance.go` | Sample mean, population variance, and uniform distribution formulas |
| `equal.go`, `floatptr.go`, `str.go` | Comparisons, pointer helpers, and format argument counting |

Use the Go standard library and the existing `tserr` dependency. Do not add dependencies, executables, CLI entry points, or HTTP wiring. Application integration belongs in consumers.

## API Contracts

- **Aggregation:** `Sum`, `ArithmeticMean`, and `Variance` return zero and an error for both nil and empty slices. They compute in `float64`; large integers can lose precision. `Variance` computes population variance (divides by the number of values, not one less).
- **Comparisons:** `EqualS` rejects nil slices but accepts two non-nil empty slices as equal. `EqualStrMaps` treats nil and empty maps as equal. Pointer comparisons treat two nil pointers as equal and exactly one nil pointer as unequal. `NearEqual` uses inclusive absolute tolerance and accepts a negative tolerance by taking its magnitude.
- **Pointer helpers:** `CopyFloatPtr` and `CopyStrPtr` preserve nil and otherwise return independent storage. Helpers do not mutate caller-owned slices, maps, or pointees.
- **Format arguments:** `CountArgs` reports the highest one-based argument position consumed, including indexed arguments and `*` width or precision. `%%` consumes no argument. It reports detected syntax errors; it does not validate argument types or guarantee full `fmt` parity.
- **Errors:** Return errors to callers rather than logging or panicking. Use `tserr` constructors for validation and mismatches, and preserve underlying errors when adding operation context.

## Go Style

- **File header:** Every new `.go` file starts with the thorsphere `Required Notice:`
  copyright line and the `PolyForm-Noncommercial-1.0.0` SPDX license header.
- **Imports:** Precede the import block with `// Import packages` and annotate
  every import inline, e.g. `"strings" // Import the strings package for string manipulation.`
- **Comments:** Doc comment on every declaration — functions (exported
  and unexported), types, and package-level vars/consts. Narrate defensive
  steps inline: `// If the user cancels, return an error.`,
  `// Return no error to indicate success.`
- **Atomic lines:** Comment every code line that carries behavior of its
  own (a call, assignment, branch, or return). Scaffolding lines (braces,
  bare closures) may go without; const-block members each carry their own
  trailing comment.
- **Structs:** Doc comment above every struct declaration, and a purpose
  comment appended to every field line, e.g.
  `Model string // The model identifier for the request.`
- **Consts, vars, and types:** Doc comments open with a complete sentence
  naming the symbol. A type's doc comment states what each instance
  represents or provides; document the zero value's meaning when it is
  not obvious. Grouped consts or vars carry one doc comment for the
  group plus a short end-of-line comment per member; ungrouped
  declarations carry a full doc comment. Typed constants may lean on the
  type's doc comment instead of a group comment. Vars follow the const
  conventions.
- **Function doc comments:** Begin with the function name and state the
  contract, not the implementation: what the function returns, or — for
  functions called for side effects — what it does. Refer to named
  parameters and results directly by name, without backquotes. Name
  results in the signature only when the comment must distinguish
  multiple results; otherwise omit them. Use idiomatic openers:
  "returns" for value-plus-error functions, "reports whether" for
  booleans. A comment that merely restates the function name or narrates
  implementation steps does not satisfy this rule — narration belongs on
  the atomic lines inside the body.

## Tests and Verification

- Add table-driven unit tests for new behavior and regressions. Prefer testing public contracts from `package lpstats_test`. Cover success and relevant edge cases, such as nil versus empty inputs, tolerance boundaries, non-finite floats, or loss of precision. Target package coverage above 85%.
- For Go changes, use a toolchain that satisfies the version in [`go.mod`](go.mod). Format changed Go files with `gofmt` and check that `gofmt -l .` is silent. Run `go build ./...`, `go test ./...`, and `go vet ./...`; measure coverage with `go test -cover ./...`.

## Changes and Commits

- Prefer compatibility for exported signatures and observable behavior. In AI-assisted reviews, recommend intentional breaking changes when the benefit justifies the migration cost. Clearly label each as a breaking change in the review response, explain why it is worth making, and state what consumers must do to migrate.
- Update affected definitions, tests, fixtures, Go documentation, and [README examples](README.md) together.
- Use scoped Conventional Commits: `<type>(<scope>)[!]: <imperative description>`. Keep the header at most 72 bytes and wrap the body at 72 columns. Explain what changed and why, and add a `BREAKING CHANGE:` footer when consumers must adapt.

---

## Human Review and Contributions

All AI-generated code requires human review, hardening, and an optimization pass before submission. Summarize what changed, what was verified, and what remains unverified so reviewers can assess the change. This is an internal workflow: [CONTRIBUTING.md](CONTRIBUTING.md) governs external contributions, and [SECURITY.md](SECURITY.md) governs private vulnerability reporting.
