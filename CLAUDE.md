# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

bsplayout draws a top-down layout (`layout.png`, `layout.json`) of a Team Fortress 2 map from its `.bsp` file, and of
GoldSrc maps (Half-Life, Counter-Strike 1.6; BSP version 30). The game is optional and only supplies the models of stock
props. Module `github.com/ampersoftware/bsplayout`, no cgo. CLI options and override config keys are documented in
`README.md`.

## Commands

```shell
go build ./...
go test ./...
go test ./pkg/walk -run '^TestGrid_FloodClimbsLedgesUpToACrouchJump$'               # single test
gofmt -l -s cmd internal pkg                          # must print nothing; fix with gofmt -w -s cmd internal pkg
go vet ./...
go run golang.org/x/tools/go/analysis/passes/shadow/cmd/shadow@latest -strict ./...   # must print nothing
go test ./pkg/bsp -run '^$' -fuzz '^FuzzParse$' -fuzztime 5m          # also FuzzEntityParser, FuzzLZMADecoder
go test ./pkg/models -run '^$' -fuzz '^FuzzPHYParser$' -fuzztime 5m   # also FuzzVPKTreeParser
go test ./pkg/layout -run '^$' -fuzz '^FuzzGenerate$' -fuzztime 5m    # whole pipeline
go run ./cmd/bsplayout draw map.bsp --out out/map --debug   # summary plus debug_1_heights, debug_2_reach, debug_3_entities .png
go run ./cmd/bsplayout inspect map.bsp                      # lumps and entities only
```

`*.bsp` files and `/out/` are gitignored, so real maps are never in the repo; tests build synthetic ones with
`internal/bsptest`.

## Architecture

`layout.Generate` (`pkg/layout/helpers.go`, run by `generator`) runs the pipeline. Each stage hands the next an
interface, implemented by an unexported struct:

1. `bsp.Open`/`bsp.Parse` turn the file into a `bsp.File`. `File.Engine()` tells Source from GoldSrc; a GoldSrc file has
   only entities, planes, nodes, leafs (with `GoldSrcContents*` values) and models, and its lumps share their Source
   indexes.
2. `entities.Extract` picks the gameplay objects. They are both output and the flood fill seeds.
3. `geom.Build` collects blocking solids, with the collision of props from a `models.Library` (pak lump, then the
   game's VPKs; nil means none), in a `geom.Scene`. GoldSrc maps have no brushes: `treeCarver` turns each leaf of a
   model's hull 0 tree into a convex cell and adds it with `AddHull`. `Scene.Index(reach)` must be called after adding
   solids and before any `Scene.Column(buf, x, y, half)`, which returns the solid height spans in a column. This is the
   only geometry query the later stages use.
4. `walk.NewGrid` derives floors per cell from `Column` with the half width of a `walk.Player`, which
   `walk.PlayerFor(file.Engine())` picks: TF2's or GoldSrc's box and jump. `Grid.Flood` runs first from spawns
   (`FromSpawn`), then from objectives, pickups and `extra_seeds` (`FromSeed`); the stronger state wins. The states
   become `reachable_from` (`spawn`, `isolated`, `none`) in the JSON.
5. `surface.Build` goes back to the scene at image resolution with half width 0, to find the visible floor under the
   reached cells and classify each pixel side as open, wall or drop. The result is a `surface.Map`.
6. `render.Draw` draws the top level of every pixel, with dashed outlines for the levels below.

`pkg/support` holds `Parallel`, the worker pool the `surface` and `render` stages share.

The CLI follows sptest, after nodex-agent's console package: `internal/console` wraps cobra and fang with
`console.NewCommand(name, handler)` and Laravel-style `Components` for output; `internal/cli/commands` has one
`NewXCommand()` per file (`draw`, `inspect`); `cmd/bsplayout/main.go` only calls `cli.NewApplication(Version)`.

Things that are easy to get wrong:

- **Multi-level everywhere.** A grid cell or pixel holds a list of floors, lowest first. Never assume one height per
  column.
- **A floor's `Z` in `walk` is the feet of a player box, not the ground surface.** Obstacles are grown by the box, so
  wall clearance and headroom are already included. The hull is narrowed by half a cell so that gaps which just fit a
  player still contain a cell centre.
- **The grid is filled lazily** in chunks as the flood reaches them. `Grid.Floors` is empty for unfilled cells. `load`
  writes shared state, so the parallel `surface` and `render` stages only read.
- **`geom.Flags`**: `Water` and `Lethal` do not block and are tested at the player's middle. `Invisible` (clips, tool
  textures) and `Sky` block; invisible solids limit movement but are not drawn as walls.
- **Doors, trains and toggled brushes count as open** (`staticClasses` and `findToggled` in `pkg/geom/builder.go`). The
  config's `solid_entities` and `ignore_entities` override this.
- **Image Y is flipped** from world Y, and whole pixel numbers are pixel corners (`layout.Transform`,
  `surface.Map.ToPixel`).
- **Props are convex hulls** (`Scene.AddHull`), not triangles, so that they are not hollow. Hulls need extra planes for
  their edges to grow correctly by the player's box. `prop_dynamic` entities that move, animate or are scaled are left
  out.

## Project rules (must read)

`.ai/rules/index.md` maps path globs to rule files. Before editing any file, read every rule whose glob matches it.
Highlights that are easy to violate:

- Interfaces in `contracts.go`, unexported implementations, exported constructors in `helpers.go`, sentinels in
  `errors.go`.
- One struct per file, snake-cased after it; each built only through an unexported `newX` declared just above it.
- No unexported package-level helper functions — put logic in methods on the struct that needs it.
- Never shadow a variable; import the standard `errors` as `stderrors` outside `errors.go`.
- Tests: every code file has a `_test.go`; names are `Test<Type>_<SentenceDescribingBehaviour>`; each package has one
  shared test helper in `<pkg>_test.go` and no others.
- **Input is untrusted.** Every offset, count and index in `bsp` is checked, and each stage caps its work
  (`maxTreeWork`, `maxSides`, `maxHullWork`, `maxTileEntries`, `maxWork`, `maxPixels`). Malformed maps must return an
  error, not panic or hang.
- **Output is deterministic**, guarded by `TestGenerate_IsDeterministic` and the fingerprints in
  `TestGenerate_OutputMatchesTheRecordedFingerprint`. Do not let map iteration or goroutine order affect results.
- Missing or approximated geometry is reported through `Document.Warnings` rather than failing the run.
- Bump `SchemaVersion` in `pkg/layout/contracts.go` when `layout.json` changes incompatibly.
- Engine constants cite their Source SDK 2013 file in a comment, or their Half-Life SDK file for GoldSrc.
- GoldSrc player clips live only in hulls 1 to 3, which are not read: every GoldSrc layout warns
  `player_clips_missing`.
- `internal/bsptest` repeats the lump constants on purpose instead of importing them from `bsp`, so that tests catch
  mistakes in the reader.
