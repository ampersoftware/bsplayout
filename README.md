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
  <a href="#contributing">Contributing</a>
</p>

<p align="center">
  <img src="art/layout.png" alt="Top-down layout of pl_upward drawn by bsplayout" width="720">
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
