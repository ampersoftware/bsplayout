---
paths:
  - 'pkg/**'
  - 'internal/**'
  - 'cmd/**'
---

# General

## One struct per file, named after it
Put each struct in a file named for it in snake case: `scene` in `scene.go`, `trackLinker` in `track_linker.go`. Small
types without fields of their own, such as `polyline` or `coordinate`, follow the same rule.

## Every struct has a private constructor
Build every struct through an unexported `newX(...)` declared directly above it in the same file, and do not write
literals of it anywhere else. Exported data types whose fields are the API, such as `geom.Options`, `layout.Config`,
`layout.Document` or `bsp.Vec3`, are exempt: callers fill them in as literals.

## Behaviour lives in methods, not loose helpers
Write private logic as an unexported method on the struct that needs it. Do not add unexported package-level functions
next to a struct. The `newX` constructor is the only one allowed, and so is a generic function such as `records[T]`,
since Go methods cannot take type parameters.

## Never shadow a variable
Do not redeclare a name an enclosing scope already declares, including `err` in `if err := ...` inside a function that
holds an `err` of its own. Assign to the outer variable with `=`, or give the inner value a name of its own.
`shadow -strict` (golang.org/x/tools/go/analysis/passes/shadow) must report nothing.

## Fail fast on programmer errors, return input errors
Panic when an invariant a developer controls is broken, such as an index the code itself computed. Anything that comes
from a map file, a model, a VPK or a config file is input: return an error for it, never panic.

## Import the standard errors package as stderrors
Outside `errors.go`, import the standard library package as `stderrors "errors"`, so that it never reads as the
package's own sentinels.

## Cover every small, verifiable change with tests
When a change adds or alters behaviour whose outcome a test can check, such as a new option, branch or error case, add
or update the tests that prove it in the same change. Skip it only for a large refactor with many unknowns, where the
tests are written once the shape settles; say so when you skip.

## Name constants after what they mean
Give every number with a meaning a named constant next to the code that uses it, with a comment saying what it is,
such as `const touch = 0.05 // the gap below which two solids count as one`. Leave plain arithmetic such as `/2` alone.
