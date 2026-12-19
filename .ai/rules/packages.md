---
paths:
  - 'pkg/*/**'
  - 'internal/*/**'
---

# Packages

## Interfaces in contracts.go, unexported implementations
Declare a package's public interfaces, func types and exported constants in `contracts.go`, with the package's doc
comment. Implement each interface with an unexported struct and check it with `var _ X = (*x)(nil)` above its
constructor. Do not export the struct.

## contracts.go declares in a fixed order
Order the declarations in `contracts.go` as: constants first, then named types (`type Flags uint8`), then func types,
then interfaces last. An unexported constant belongs in the file of the struct that uses it.

## Exported constructors in helpers.go
Put exported functions such as `NewScene()`, `Build(...)` and `Open(...)` in `helpers.go`. Each one only calls the
unexported `newX` of what it returns, and returns the interface, never the struct.

## Sentinel errors in errors.go
Declare a package's `Err...` sentinels in `errors.go`, and wrap them with `fmt.Errorf("%w: ...", ErrX)` so callers can
test for them with `stderrors.Is`.

## Commands live one per file
Each subcommand is a `NewXCommand()` in its own file in `internal/cli/commands`, built with `console.NewCommand`. Its
flags are fields of an unexported `xCommand` struct whose `run` method is the handler. `cmd/bsplayout/main.go` only
calls `cli.NewApplication(Version)`. A handler reports a failure through `Components().Error` and returns
`console.ErrFailure`, and returns any other error only for a mistake in the arguments, so that fang prints the usage.
