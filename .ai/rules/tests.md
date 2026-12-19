---
paths:
  - 'pkg/**/*_test.go'
  - 'internal/**/*_test.go'
---

# Tests

## Every source file has a test file
Give each `foo.go` that contains logic a matching `foo_test.go`. Files that only declare things are exempt:
`contracts.go`, `errors.go`, `options.go`, data types without methods and structs whose constructor only sets fields.
`cmd/bsplayout/main.go` is tested through `internal/cli`.

## Test names describe behaviour
Name tests `Test<Type>_<SentenceDescribingTheBehaviour>`, for example `TestGrid_FloodClimbsLedgesUpToACrouchJump`. Tests
of an exported function are named after it: `TestBuild_ReturnsAnIndexableScene`.

## One shared helper file per package
Each package keeps its test helpers, such as scene builders, fake maps and `call(t, cmd, args...)`, in `<pkg>_test.go`.
Do not declare helpers in any other test file.

## Build maps with bsptest
Tests that need a map write one with `internal/bsptest`: boxes, hills, props, entities and a pak. Real `.bsp` files are
never committed.

## Assert on behaviour, not on internals that may move
Check what a stage produces: floors, levels, pixels, the document. Reach into unexported fields only where the
behaviour cannot be seen from outside, such as a work cap.

## Fuzz every parser
Each parser of untrusted input has a `Fuzz...` test seeded with a valid file.
