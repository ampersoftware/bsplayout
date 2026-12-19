# Contributing to bsplayout

Thanks for helping out. Bug reports, fixes for maps that come out wrong, and documentation improvements are all
welcome.

## Reporting a bug

Open an issue with the name of the map and where to get it, the command you ran, and what looks wrong in the layout.
Attach `layout.png` and the three images `bsplayout draw --debug` writes: they show the heights found, the floors
reached and where the entities landed, which usually tells which stage went wrong. Never attach a map you may not share.

## Setting up

You need Go (the version in [`go.mod`](go.mod)). Nothing else: the tests write the small maps they need themselves, so no
game and no real map is involved.

```shell
git clone https://github.com/ampersoftware/bsplayout.git
cd bsplayout
go test ./...
```

To try a change on a real map:

```shell
go run ./cmd/bsplayout draw path/to/map.bsp --out out/map --debug
```

`*.bsp` files and `/out/` are ignored by git, so real maps never end up in the repository.

## Checks

Every pull request runs these on Linux, Windows and macOS. Run them before you push:

```shell
go build ./...
go test ./...
go vet ./...
gofmt -l -s cmd internal pkg                                                          # must print nothing
go run golang.org/x/tools/go/analysis/passes/shadow/cmd/shadow@latest -strict ./...   # must print nothing
```

Changes to a parser or to the pipeline should also survive a few minutes of fuzzing. CI runs each target for a minute:

```shell
go test ./pkg/bsp -run '^$' -fuzz '^FuzzParse$' -fuzztime 5m            # also FuzzEntityParser, FuzzLZMADecoder
go test ./pkg/models -run '^$' -fuzz '^FuzzPHYParser$' -fuzztime 5m     # also FuzzVPKTreeParser
go test ./pkg/layout -run '^$' -fuzz '^FuzzGenerate$' -fuzztime 5m      # the whole pipeline
```

## Conventions

The codebase keeps a consistent shape, written down in [`.ai/rules`](.ai/rules/index.md). A pull request is much easier
to review when it follows it:

- Interfaces live in `contracts.go`, implementations are unexported, and exported constructors live in `helpers.go`.
- One struct per file, named after it in snake case, built only through an unexported `newX` declared just above it.
- No unexported package-level helper functions: put the logic in a method on the struct that needs it.
- Never shadow a variable.
- Every code file has a `_test.go`. Test names read `Test<Type>_<SentenceDescribingBehaviour>`, and each package has one
  shared test helper in `<pkg>_test.go`.
- Maps are untrusted input. Check every offset, count and index, cap the work, and return an error rather than panic.
- The output is deterministic. If a change alters it on purpose, update the fingerprints in
  `TestGenerate_OutputMatchesTheRecordedFingerprint` and say so in the pull request.
- Engine constants name the Source SDK 2013 file they come from.

## Pull requests

- Keep each pull request to one change, and add tests for it.
- Write the title as a plain sentence describing the change, such as "Treat func_tracktrain as open". Titles become the
  release notes and the [changelog](CHANGELOG.md) as they are.
- Changes that users won't notice (CI, refactors, internal tests) can carry the `skip-changelog` label to stay out of
  the release notes.

## Releasing

Maintainers publish a release from GitHub's Releases page, with a new `MAJOR.MINOR.PATCH` tag and generated release
notes. Publishing runs the tests, then [GoReleaser](https://goreleaser.com) ([`.goreleaser.yaml`](.goreleaser.yaml))
builds `bsplayout` for Linux, Windows and macOS (amd64 and arm64) and attaches the archives and `checksums.txt` to the
release, and its notes are added to [`CHANGELOG.md`](CHANGELOG.md). To try the build locally, run
`goreleaser release --snapshot --clean`.
