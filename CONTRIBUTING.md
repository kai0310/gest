# Contributing

Thank you for helping. Bug reports, ideas and pull requests are all welcome.

## Reporting a bug

Please include the smallest test that shows the problem, what you expected, what happened, and the output of `go version`.

## Working on the code

You need Go 1.25 or later. The `laravel` module needs Go 1.27; the Go command downloads it by itself.

```sh
make tools   # once: installs the pinned golangci-lint
make fmt     # formats the code with gofumpt and sorts the imports
make check   # the formatting, the linters and the tests of both modules
```

`make check` must pass before a pull request is merged. CI runs the same checks, and the tests on Linux, macOS and Windows. The linters and their settings are in `.golangci.yml`.

Files under `testdata` are left out of formatting and linting: they misuse the library on purpose, and tests check their line numbers.

### Layout

| | |
|---|---|
| `gest.go` | `Suite`, registering tests and groups, hooks, reporting misuse |
| `case.go` | `Case`: datasets and the modifiers such as `Skip` and `Only` |
| `run.go` | running the registered tests as subtests |
| `current.go`, `goroutine.go` | finding the running test from the goroutine; `This`, `Let` |
| `expect.go` | `Expect` and the `To…` methods |
| `convert.go` | comparing and converting values of different types |
| `throw.go` | catching and matching panics |
| `format.go` | how values and differences are shown in failures |
| `select.go` | choosing tests by name, group or todo through the environment |
| `cmd/gest` | the `gest` command, a few lines around `internal/runner` |
| `internal/runner` | the runner: `options.go` reads the arguments, `packages.go` picks packages for `--dirty` and `--shard`, `report.go` collects the events of `go test`, `printer.go`, `coverage.go` and `junit.go` show them, `signals.go` stops `go test` |
| `laravel/command` | the `test` command for Laravel Go applications |
| `laravel` | helpers for Laravel Go, a module of its own |
| `examples` | examples that are run as tests |
| `testdata` | tests that fail on purpose; the real tests run them and check the output |

### Guidelines

- A change in behaviour comes with a test. A fix comes with a test that fails without it.
- Failure messages are part of the product. When you add an expectation, test its message, and test it with `Not`.
- A mistake in how a test is written (a wrong type, a missing `With`) should fail with a message that names the line to fix. It must never pass silently.
- The library itself depends only on the standard library.
- Comments and messages are in English. Document every exported name.
- New names are added with care, because users dot-import the package. Prefer the name Pest uses.

## Releasing

See [RELEASING.md](RELEASING.md).
