# The runner

`gest` runs `go test` and prints the results in a readable way. It is optional: tests written with the library run with plain `go test` too, and `gest` prints the results of any Go tests, not only those written with the library.

```sh
go install github.com/kai0310/gest/cmd/gest@latest
```

## Usage

```sh
gest                              # tests ./...
gest -race -count=1               # flags only: still ./...
gest ./cart -run TestCart -race   # everything else is passed to go test
gest -p --filter "starts empty"   # the flags of Pest
gest --coverage --min=80
gest --version
```

Arguments that `gest` does not know are passed to `go test` as they are, so packages, `-run`, `-race`, `-count`, `-tags`, `-timeout` and the rest work as usual.

## Flags

The flags have the names they have in Pest. A value follows its flag after `=` or as the next argument.

| Flag | What it does |
|---|---|
| **Choosing tests** | |
| `--filter=PATTERN` | runs the tests whose name matches; see [choosing which tests run](writing-tests.md#choosing-which-tests-run) |
| `--exclude-filter=PATTERN` | leaves out the tests whose name matches |
| `--group=NAME`, `--exclude-group=NAME` | runs, or leaves out, the tests of a [named group](writing-tests.md#named-groups); several with commas |
| `--todos` | lists the tests that are still to be written, without running the others |
| `--dirty` | tests the packages that have uncommitted changes in a Go file. A module nested in this one is left out |
| `--shard=INDEX/TOTAL` | tests one part of the packages, such as `--shard=1/4`, to split a suite over CI jobs |
| `--ci` | fails when a test is marked with `Only()`; the same as setting `CI=true` |
| **Running** | |
| `--parallel`, `-p` | tests packages in parallel. `go test` already does, so this changes nothing; see below |
| `--processes=N` | tests `N` packages at a time (`go test -p N`) |
| `--bail`, `--stop-on-failure` | stops at the first failure (`go test -failfast`) |
| `--order-by=random` | runs the tests in random order (`go test -shuffle=on`) |
| `--random-order-seed=N` | runs them in the random order of seed `N` (`go test -shuffle=N`) |
| **Reporting** | |
| `--compact` | prints only packages, failures and the summary |
| `--profile` | lists the ten slowest tests |
| `--colors=never\|always\|auto` | when to use colors; `--no-color` is `--colors=never` |
| `--log-junit=FILE` | writes the results as JUnit XML |
| **Coverage** | |
| `--coverage` | prints the coverage of each package |
| `--min=N` | fails when the total coverage is below `N` percent |
| `--exactly=N` | fails when the total coverage is not `N` percent |
| `--coverage-html=FILE` | writes the coverage as an HTML page (`go tool cover -html`) |
| `-coverprofile=FILE` | also keeps the coverage profile |

### Parallel

In Pest, `--parallel` runs test files in several processes. The counterpart in Go is the package: `go test` builds one test program per package and runs as many of them at a time as there are CPUs, without being asked. So `gest -p` and `gest --parallel` are accepted and change nothing, and `--processes=N` sets how many run at a time.

`-p` and `-parallel` are also flags of `go test`, where they take a number. Given a number, as in `-p 4` or `-parallel=4`, they are passed to `go test` as before.

Within one package, tests run one after another unless they are marked with [`.Parallel()`](writing-tests.md#parallel-tests). `gest` does not make them parallel by itself: tests of one package share the variables of their test function, so that would break tests that are correct today.

### Flags of Pest that are not there

| Pest | Instead |
|---|---|
| `--retry` | not there yet. `go test` has no record of what failed last time |
| `--watch` | not there. Use a file watcher that runs `gest` |
| `--mutate`, `--arch`, `--type-coverage`, `--update-snapshots` | no mutation, architecture or snapshot testing |
| `--testsuite`, `--test-directory`, `--configuration` | pass packages: `gest ./tests/feature` |
| `--list-tests` | `go test -list .` lists the test functions |
| `--stop-on-warning`, `--fail-on-risky`, `--display-deprecations`, … | Go tests have no warnings, risky tests, notices or deprecations |
| `--coverage-clover`, `--coverage-cobertura`, … | `-coverprofile=FILE`, and a converter for the format you need |
| `--teamcity`, `--testdox` | `--log-junit=FILE`, or `go test -json` |

## What it prints

Each package is printed when it finishes:

```
   PASS  github.com/kai0310/gest/examples/cart
  ✓ TestCart › it starts empty
  ✓ TestCart › with two apples › it adds up the total
  - TestCart › it syncs with the bank → the sandbox is down
  … TestCart › applies a coupon → TODO
```

`✓` passed, `⨯` failed, `-` skipped, `…` todo. A test that took 10 ms or more shows its time.

`?` marks a test that did not finish, because a panic or a timeout ended its package while it was running. With `-count`, a test is listed once for every time it ran.

Failures follow, each with its output and the lines around the place it failed. That place is the first failed expectation, or else the last line the test reported:

```
   FAILED  github.com/kai0310/gest/examples/cart TestCart › it starts empty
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
   93.4% github.com/kai0310/gest
   90.8% github.com/kai0310/gest/cmd/gest
   92.1% total
```

The total counts statements across all the packages tested. `--min`, `--exactly`, `--coverage-html` and `-coverprofile=FILE` turn `--coverage` on.

## Exit status

| Status | Meaning |
|---|---|
| 0 | every test passed, and the coverage is not below `--min` |
| 1 | a test failed or did not finish, a package did not build, or the coverage is below `--min` |
| 2 | `gest` was called with a wrong flag, or could not start `go test` |

## Colors

Colors are used when the output is a terminal. `--no-color` or the [`NO_COLOR`](https://no-color.org/) variable turns them off; `FORCE_COLOR` turns them on.

## Stopping

On Ctrl+C or `SIGTERM`, `gest` stops `go test` and the tests it is running, and prints the results it has so far. A second signal kills tests that do not stop.

## In CI

```yaml
- uses: actions/setup-go@v5
  with:
    go-version: stable
- run: go run github.com/kai0310/gest/cmd/gest@latest -race --min=80
```
