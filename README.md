<h1 align="center">bsplayout</h1>

<p align="center">
  <strong>Draw clean top-down layouts of Team Fortress 2, Half-Life and Counter-Strike 1.6 maps from their .bsp files.</strong>
</p>

<p align="center">
  <a href="https://github.com/ampersoftware/bsplayout/actions/workflows/run-tests.yml"><img src="https://github.com/ampersoftware/bsplayout/actions/workflows/run-tests.yml/badge.svg" alt="Tests"></a>
  <a href="https://github.com/ampersoftware/bsplayout/releases/latest"><img src="https://img.shields.io/github/v/release/ampersoftware/bsplayout" alt="Latest release"></a>
  <a href="https://pkg.go.dev/github.com/ampersoftware/bsplayout"><img src="https://pkg.go.dev/badge/github.com/ampersoftware/bsplayout.svg" alt="Go Reference"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/ampersoftware/bsplayout" alt="Go version">
  <img src="https://img.shields.io/badge/VBSP-20-orange" alt="VBSP 20">
  <img src="https://img.shields.io/badge/GoldSrc-30-orange" alt="GoldSrc 30">
</p>

<p align="center">
  <a href="#installing">Installing</a> ·
  <a href="#drawing-a-map">Drawing a map</a> ·
  <a href="#goldsrc-maps">GoldSrc maps</a> ·
  <a href="#overrides">Overrides</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#contributing">Contributing</a>
</p>

---

bsplayout reads a map's `.bsp` file, works out where a player can walk, and draws that area from above, with height
shading, walls and ledges. Next to the image it writes the metadata needed to place icons on it: spawns, control points,
pickups, payload tracks and a world-to-pixel transform. It needs no manual input, and only the collision of stock props
needs an installed game.

## Installing

Download a binary for Linux, Windows or macOS from the [latest release](https://github.com/ampersoftware/bsplayout/releases/latest),
or build it with Go (the version in [`go.mod`](go.mod)):

```shell
go install github.com/ampersoftware/bsplayout/cmd/bsplayout@latest
```

## Drawing a map

Give `bsplayout draw` the map and a directory to write to:

```shell
bsplayout draw cp_process_final.bsp --out layouts/cp_process_final
```

It writes two files there, and creates the directory when it is missing:

- `layout.png`: the playable area with height shading, walls and ledges. The rest is transparent.
- `layout.json`: the image size, world bounds, world-to-pixel transform, entities, payload tracks and warnings.

To place something yourself, use the transform from `layout.json`:

```
pixel.x = world.x * scale_x + offset_x
pixel.y = world.y * scale_y + offset_y
```

Whole numbers are pixel corners, so the middle of the top left pixel is `0.5, 0.5`.

`draw` takes these options:

| Option | Meaning |
| --- | --- |
| `--out <dir>` | Output directory, created when missing. Required |
| `--game <dir>` | The game's `tf` directory, for the models of props. Found by itself for maps inside it |
| `--cell 8` | Size in units of the grid used to find reachable floor, from 2 to 32 |
| `--config <file>` | JSON file with [overrides](#overrides) |
| `--debug` | Print a summary and write `debug_1_heights.png`, `debug_2_reach.png` and `debug_3_entities.png` |

Solid props block players with their physics mesh. Maps pack their custom models, but stock ones are only in the game,
so point `--game` at your `tf` directory when the map lives elsewhere. Without it, crates, bridges and stairs may be
missing, and the `prop_models_missing` warning says how many props that affects.

To see what a map file holds without drawing it, use `inspect`. It lists the lumps, the record counts and the entities
by class:

```shell
bsplayout inspect cp_process_final.bsp
```

### Warnings

Anything bsplayout had to leave out or guess is listed under `warnings` in `layout.json`, and printed by `draw`. Each
has a stable `code`, such as `prop_models_missing`, `control_point_unreachable` or `toggled_brushes`, a message, and a
`count` where one makes sense. A warning never fails the run.

### Reachability

Every entity in `layout.json` has a `reachable_from`:

| Value | Meaning |
| --- | --- |
| `spawn` | Can be walked to from a team spawn |
| `isolated` | On drawn floor that the spawns do not connect to, usually because the way leads over a prop, lift or teleporter |
| `none` | Has no drawn floor |

## GoldSrc maps

bsplayout also draws maps of the GoldSrc engine: Half-Life, Counter-Strike 1.6 and their mods. It recognises them by their
BSP version, 30, so the command is the same:

```shell
bsplayout draw cstrike/maps/de_dust2.bsp --out layouts/de_dust2
```

The player is GoldSrc's: 32 units wide, 72 tall and 36 ducked, with a crouch-jump that reaches 63 units. Counter-Strike
maps get these entity types and teams:

| Type | From |
| --- | --- |
| `spawn` | `info_player_start` (team `ct`), `info_player_deathmatch` (team `t`) and `info_vip_start` |
| `bomb_site` | `func_bomb_target` and `info_bomb_target` |
| `buy_zone` | `func_buyzone`, with the team its `team` key names |
| `hostage`, `rescue_zone` | `hostage_entity`, `func_hostage_rescue` and `info_hostage_rescue` |
| `vip_zone`, `escape_zone` | `func_vip_safetyzone` and `func_escapezone` |
| `weapon` | `armoury_entity` and `weapon_*` |

A map counts as Counter-Strike when it has one of these entities or more than one `info_player_start`. Otherwise it is
treated as Half-Life: its spawns have no team, and its `item_healthkit`, `item_battery`, `ammo_*` and `weapon_*` become
`health`, `armor`, `ammo` and `weapon` pickups.

GoldSrc maps keep no brushes, so their solids come from the BSP tree that the engine traces points through. Player clips
are only in the trees of the bigger hulls, which bsplayout does not read, so an area that only a clip closes off can show
as playable. The `player_clips_missing` warning says so on every GoldSrc map.

## Overrides

Most maps need no configuration. When one does, pass a JSON file with `--config`. It may hold any of these keys, shown
with their defaults:

```json
{
  "units_per_pixel": 4,
  "margin": 64,
  "jump_height": 0,
  "ignore_entities": ["some_gate"],
  "solid_entities": ["func_door"],
  "extra_seeds": [[0, 512, 64]]
}
```

| Key | Meaning |
| --- | --- |
| `units_per_pixel` | World size of an image pixel, from 1 to 64 |
| `margin` | Empty space around the layout, in units |
| `jump_height` | The highest ledge a player can get onto, from 18 to 1024. 0 means the game's: 72 in TF2, 63 in GoldSrc |
| `ignore_entities` | Brush entities and `prop_dynamic`s, by targetname or classname, that let players through |
| `solid_entities` | Brush entities and `prop_dynamic`s, by targetname or classname, that block players |
| `extra_seeds` | World positions that count as reachable, for areas only a teleporter leads to |

Doors, trains and brushes the map toggles count as open unless `solid_entities` names them. Unknown keys are an error,
so a typo does not go unnoticed.

## How it works

| Package | Job |
| --- | --- |
| [`pkg/bsp`](pkg/bsp) | Reads VBSP version 20, including LZMA lumps, and GoldSrc version 30 |
| [`pkg/entities`](pkg/entities) | Picks the gameplay objects and payload tracks |
| [`pkg/models`](pkg/models) | Reads the collision of props from the map's pak lump and the game's VPK files |
| [`pkg/geom`](pkg/geom) | Collects the solids that block players into a `Scene`, from brushes or from GoldSrc BSP trees |
| [`pkg/walk`](pkg/walk) | Builds a multi-level height `Grid` and flood fills it from the spawns |
| [`pkg/surface`](pkg/surface) | Samples the reached floors at image resolution into a `Map` |
| [`pkg/render`](pkg/render) | Draws the image |
| [`pkg/layout`](pkg/layout) | Runs the stages and builds the document |

The packages can be used on their own. `layout.Generate` runs the whole pipeline:

```go
file, err := bsp.Open("cp_process_final.bsp")
if err != nil {
	return err
}
library, err := models.Open(file.Pak(), "/path/to/tf")
if err != nil {
	return err
}
defer library.Close()

result, err := layout.Generate("cp_process_final", file, library, 8, layout.DefaultConfig())
```

The output is deterministic: the same map gives the same image and document, byte for byte. Maps are untrusted input,
so a damaged file returns an error rather than crashing or hanging.

## Changelog

See [`CHANGELOG.md`](CHANGELOG.md).

## Contributing

Issues and pull requests are welcome. [`CONTRIBUTING.md`](CONTRIBUTING.md) covers setting up, the checks every pull
request must pass and the conventions the code follows. In short:

```shell
go build ./...
go test ./...
go vet ./...
gofmt -l -s cmd internal pkg   # must print nothing
```

## Acknowledgements

bsplayout is not affiliated with Valve. Team Fortress 2 and the Source engine are the work of
[Valve](https://www.valvesoftware.com/), and the engine constants follow the
[Source SDK 2013](https://github.com/ValveSoftware/source-sdk-2013) and the
[Half-Life SDK](https://github.com/ValveSoftware/halflife).
