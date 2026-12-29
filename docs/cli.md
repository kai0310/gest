# The runner

`earwig` runs `go test` and prints the results in a readable way. It is optional: tests written with the library run with plain `go test` too, and `earwig` prints the results of any Go tests, not only those written with the library.

```sh
go install github.com/kai0310/earwig/cmd/earwig@latest
```

## Usage

```sh
earwig                              # tests ./...
earwig -race -count=1               # flags only: still ./...
earwig ./cart -run TestCart -race   # everything else is passed to go test
earwig --compact                    # only packages, failures and the summary
earwig --coverage                   # coverage of each package
earwig --min=80                     # fail when the total coverage is below 80%
earwig -coverprofile=cover.out      # also keep the coverage profile
earwig --no-color
earwig --version
```

Arguments that `earwig` does not know are passed to `go test` as they are, so packages, `-run`, `-race`, `-count`, `-tags`, `-timeout` and the rest work as usual.

## What it prints

Each package is printed when it finishes:

```
   PASS  github.com/kai0310/earwig/examples/cart
  ✓ TestCart › it starts empty
  ✓ TestCart › with two apples › it adds up the total
  - TestCart › it syncs with the bank → the sandbox is down
  … TestCart › applies a coupon → TODO
```

`✓` passed, `⨯` failed, `-` skipped, `…` todo. A test that took 10 ms or more shows its time.

`?` marks a test that did not finish, because a panic or a timeout ended its package while it was running. With `-count`, a test is listed once for every time it ran.

Failures follow, each with its output and the lines around the place it failed. That place is the first failed expectation, or else the last line the test reported:

```
   FAILED  github.com/kai0310/earwig/examples/cart TestCart › it starts empty
      cart_test.go:21: expected 1
          to be 0

      20 │     It("starts empty", func() {
  ➜   21 │         Expect(c.Total()).ToBe(0)
      22 │     })
```

A block marked `OUTPUT` instead of `FAILED` is what a group printed itself, for example in `BeforeAll`, when one of its tests failed. It is shown for context and is not counted as a failure.

Build errors and panics are shown as failures of the package or the test. A panic is shown with the test that panicked.

`go test` writes the spaces of a test name as underscores. The runner turns the underscores of subtests back into spaces, so a name that had an underscore of its own is shown with a space.

## Coverage

```
   93.4% github.com/kai0310/earwig
   90.8% github.com/kai0310/earwig/cmd/earwig
   92.1% total
```

The total counts statements across all the packages tested. `--min` and `-coverprofile=FILE` turn `--coverage` on.

## Exit status

| Status | Meaning |
|---|---|
| 0 | every test passed, and the coverage is not below `--min` |
| 1 | a test failed or did not finish, a package did not build, or the coverage is below `--min` |
| 2 | `earwig` was called with a wrong flag, or could not start `go test` |

## Colors

Colors are used when the output is a terminal. `--no-color` or the [`NO_COLOR`](https://no-color.org/) variable turns them off; `FORCE_COLOR` turns them on.

## Stopping

On Ctrl+C or `SIGTERM`, `earwig` stops `go test` and the tests it is running, and prints the results it has so far. A second signal kills tests that do not stop.

## In CI

```yaml
- uses: actions/setup-go@v5
  with:
    go-version: stable
- run: go run github.com/kai0310/earwig/cmd/earwig@latest -race --min=80
```
