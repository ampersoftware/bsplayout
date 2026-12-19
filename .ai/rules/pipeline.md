---
paths:
  - 'pkg/**'
  - 'internal/bsptest/**'
---

# Pipeline

## Input is untrusted
Check every offset, count and index read from a map, model or VPK before using it, and cap the work each stage does
(`maxTreeWork`, `maxSides`, `maxHullWork`, `maxTileEntries`, `maxWork`, `maxPixels`). New parsing or geometry code needs
the same. A malformed map returns an error wrapping the package's sentinel; it must never panic or hang.
`FuzzParse` and `FuzzGenerate` keep this honest.

## Output is deterministic
The same map gives the same `layout.png` and `layout.json`, byte for byte. Never let map iteration or goroutine order
reach the output: sort keys, or keep a fixed list such as `warnedKinds`. `TestGenerate_IsDeterministic` and
`TestGenerate_OutputMatchesTheRecordedFingerprint` guard this; when a change to the output is intended, update the
fingerprints and say so in the changelog.

## Cite the engine for every engine constant
A constant that comes from Source, such as a player size, a solid type or a lump number, names its Source SDK 2013 file
in its comment: `// SF_WALL_START_OFF from game/server/bmodels.cpp`.

## Report approximations as warnings
Missing or approximated geometry, such as props without a model or brushes treated as open, goes into
`Document.Warnings` with a stable `code`. It never fails the run.

## Version the document
Bump `SchemaVersion` in `pkg/layout/contracts.go` when `layout.json` changes incompatibly: a field renamed, removed or
given another meaning. Adding a field is compatible.

## Floors are lists
A grid cell or pixel holds a list of floors, lowest first. Never assume one height per column.

## bsptest repeats the format on purpose
`internal/bsptest` writes map files from its own copies of the lump constants. Do not import them from `pkg/bsp`, so that
tests catch mistakes in the reader.
