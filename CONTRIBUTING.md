# Contributing

Thank you for helping. Bug reports, ideas and pull requests are all welcome.

## Reporting a bug

Please include the smallest test that shows the problem, what you expected, what happened, and the output of `go version`.

## Working on the code

You need Go 1.25 or later. The `laravel` module needs Go 1.27; the Go command downloads it by itself.

```sh
gofmt -l .                        # prints nothing when the code is formatted
go vet ./...
go test -race ./...
(cd laravel && go vet ./... && go test -race ./...)
```

All of these must pass before a pull request is merged. CI runs them on Linux and macOS.

### Layout

| | |
|---|---|
| `earwig.go` | suites, tests, groups, hooks, datasets |
| `current.go` | finding the running test from the goroutine; `This`, `Let` |
| `expect.go` | `Expect` and the `To…` methods |
| `format.go` | how values and differences are shown in failures |
| `cmd/earwig` | the runner |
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
