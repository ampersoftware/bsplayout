# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased](https://github.com/ampersoftware/bsplayout/commits/main)

### Changed

* The tool is now `bsplayout`, in the module `github.com/ampersoftware/bsplayout`. It was called `maplayout`.
* Layouts are drawn with `bsplayout draw <map.bsp> --out <dir>`, which takes the same options as before.
* The pipeline's packages moved from `internal/` to `pkg/`, so they can be used as a library. Its stages are interfaces
  now: `bsp.File`, `models.Library`, `geom.Scene`, `walk.Grid` and `surface.Map`.

### Added

* `bsplayout inspect <map.bsp>` summarises the lumps and entities of a map without drawing it.
* `bsplayout --version`.
* Release binaries for Linux, Windows and macOS.
