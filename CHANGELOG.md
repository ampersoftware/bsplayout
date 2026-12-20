# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased](https://github.com/ampersoftware/bsplayout/commits/main/compare/0.0.1...HEAD)

### Changed

* `jump_height` defaults to 0, which stands for the jump of the map's game.
  
* The tool is now `bsplayout`, in the module `github.com/ampersoftware/bsplayout`. It was called `maplayout`.
  
* Layouts are drawn with `bsplayout draw <map.bsp> --out <dir>`, which takes the same options as before.
  
* The pipeline's packages moved from `internal/` to `pkg/`, so they can be used as a library. Its stages are interfaces
  now: `bsp.File`, `models.Library`, `geom.Scene`, `walk.Grid` and `surface.Map`.
  

### Added

* GoldSrc maps (BSP version 30) of Half-Life, Counter-Strike 1.6 and their mods. Their solids are carved from the BSP
  tree of each model, and the flood fill uses GoldSrc's player. Counter-Strike objectives get the entity types
  `bomb_site`, `buy_zone`, `hostage`, `rescue_zone`, `vip_zone` and `escape_zone`, and spawns get the teams `ct` and
  `t`. Half-Life pickups add the types `weapon` and `armor`. Every GoldSrc map warns `player_clips_missing`, as player
  clips are not read.
* `walk.Player` holds the player's box and jump. `walk.NewGrid` takes one, and `walk.TF2Player`, `walk.GoldSrcPlayer`
  and `walk.PlayerFor` return them. It replaces the constants `HullHalfWidth`, `StandHeight` and `DuckHeight` and
  `walk.DefaultMoves`.
* `bsplayout inspect <map.bsp>` summarises the lumps and entities of a map without drawing it.
* `bsplayout --version`.
* Release binaries for Linux, Windows and macOS.

## [0.0.1](https://github.com/ampersoftware/bsplayout/commits/main/compare/main...0.0.1) - 2026-12-20

<!-- Release notes generated using configuration in .github/release.yml at main -->
### What's Changed

* Counter-Strike Parser by @moonlydays in https://github.com/ampersoftware/bsplayout/pull/1

### New Contributors

* @moonlydays made their first contribution in https://github.com/ampersoftware/bsplayout/pull/1

**Full Changelog**: https://github.com/ampersoftware/bsplayout/commits/0.0.1
