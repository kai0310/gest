# Writing tests

- [A suite](#a-suite)
- [Tests](#tests)
- [Groups](#groups)
- [Hooks](#hooks)
- [Datasets](#datasets)
- [Skipping, todos and `Only`](#skipping-todos-and-only)
- [Expecting a panic](#expecting-a-panic)
- [Parallel tests](#parallel-tests)
- [The `*testing.T`](#the-testingt)
- [Running a single test](#running-a-single-test)

## A suite

```go
package cart_test

import (
    "testing"

    . "github.com/kai0310/gest"
)

func TestCart(t *testing.T) {
    defer Suite(t)()

    It("starts empty", func() {
        Expect(cart.New().Items()).ToBeEmpty()
    })
}
```

`defer Suite(t)()` must be the first statement of the test function, with both pairs of parentheses. `Suite(t)` opens the suite; the function it returns runs it when the test function returns.

Everything after that line only *registers* tests and hooks. They run afterwards, in the order they were written. So do not put code that the tests depend on between them: put it in a hook.

You can have as many test functions and files as you like, and mix them with ordinary Go tests in the same package.

If you would rather not dot-import, a named import works too: `e.It(...)`, `e.Expect(...)`.

## Tests

```go
It("starts empty", func() { ... })     // runs as "it starts empty"
Test("an empty cart", func() { ... })  // runs as "an empty cart"
```

`It` and `Test` differ only in the name.

## Groups

```go
Describe("with two apples", func() {
    BeforeEach(func() { ... })

    It("adds up the total", func() { ... })
})
```

Groups nest. Hooks inside a group apply only to its tests.

## Hooks

```go
BeforeAll(func() { ... })   // once, before the first test of the scope
BeforeEach(func() { ... })  // before every test of the scope
AfterEach(func() { ... })   // after every test of the scope, even when it failed
AfterAll(func() { ... })    // once, after the last test of the scope
```

A scope is the suite or a `Describe`. A hook applies to every test of its scope, wherever in the scope it is written.

For one test, the order is:

1. `BeforeEach` hooks, from the outermost scope in. Within a scope, in the order written.
2. The test.
3. `AfterEach` hooks, from the innermost scope out. Within a scope, in the order written.

`AfterEach` runs before the cleanups of the test, so what the test set up with `This().TempDir()` or `This().Cleanup(...)` is still there.

When a `BeforeEach` fails, the test fails and its body does not run. The `AfterEach` hooks of that scope, and of the scopes inside it, do not run either, because what they would tidy up was never set up. Those of the scopes around it still do. `AfterAll` follows the same rule for `BeforeAll`.

`BeforeAll` does not run when every test of its scope is skipped.

## Datasets

`With` runs a test once per row. The values of a row become the arguments of the test.

```go
It("adds", func(a, b, sum int) {
    Expect(a + b).ToBe(sum)
}).With(Rows{
    {1, 2, 3},
    {2, 3, 5},
})
```

For a test with one parameter, pass the values themselves:

```go
It("rejects a quantity below one", func(quantity int) { ... }).With(0, -1)
```

Name the rows with a `Dataset`. They run in the order of their names:

```go
Test("shipping is free from 5,000", func(total, fee int) {
    Expect(cart.Shipping(total)).ToBe(fee)
}).With(Dataset{
    "just below": {4999, 500},
    "exactly":    {5000, 0},
})
```

Calling `With` again combines every row with every new row:

```go
Test("every size in every color", func(size string, color string) { ... }).
    With("S", "M", "L").
    With("red", "blue")   // 6 runs
```

Rules for the values:

- The number of values must match the number of parameters, and each value must fit its parameter. Otherwise that run fails with a message that says which argument does not fit.
- Numbers are converted when the value stays the same: `3` fits `int64`, `float64` and `uint8`; `300` does not fit `uint8`, and `-1` does not fit `uint`.
- A string or a boolean fits a named type of the same kind, such as `type Status string`.
- `nil` fits pointers, interfaces, slices, maps, funcs and channels.
- Any value other than `Rows` and `Dataset` is one argument. `With([]int{1, 2})` passes one slice; it does not run twice.

## Skipping, todos and `Only`

```go
It("syncs with the bank", func() { ... }).Skip("the sandbox is down")
It("uses the keychain", func() { ... }).SkipIf(runtime.GOOS != "darwin", "macOS only")

Todo("applies a coupon")
It("applies a coupon")                    // the same: no body yet
It("applies a coupon", func() { ... }).Todo()
```

`Skip` and `SkipIf` also work on `Describe`, where they skip the whole group.

`Only` runs just that test, or that group, and skips the rest of the suite:

```go
It("is the one I am working on", func() { ... }).Only()
```

It is easy to commit an `Only` by accident, so a suite that contains one fails when the `CI` environment variable is set. An `Only` on a test that is skipped anyway has no effect.

## Expecting a panic

`Throws` expects the whole test to panic. A string must be part of the panic message; an error must match the panic value with `errors.Is`.

```go
It("refuses a negative price", func() {
    cart.MustAdd("apple", -1)
}).Throws("price")
```

For a single call, use [`ToThrow`](expectations.md#errors-and-panics). For errors that are returned, use [`ToMatchError`](expectations.md#errors-and-panics).

## Parallel tests

```go
It("renders the invoice", func() { ... }).Parallel()

Describe("reports", func() {
    ...
}).Parallel()   // every test of the group
```

`Parallel` calls `t.Parallel()`. Parallel tests of the same scope run together after its other tests.

Tests share the variables around them. That is fine for tests that run one after another, but parallel tests would read and write the same variable at once. Give each test a value of its own with `Let`:

```go
c := Let(func() *cart.Cart { return cart.New() })

It("starts empty", func() {
    Expect(c().Items()).ToBeEmpty()
}).Parallel()

It("holds what was added", func() {
    c().Add("apple", 150, 1)

    Expect(c().Items()).ToHaveKey("apple")
}).Parallel()
```

`Let` builds the value the first time a test calls it, and returns the same value for the rest of that test, hooks included. The next test gets a new one. If building it fails the test, later uses in that test fail too instead of getting an empty value.

## The `*testing.T`

`This()` returns the `*testing.T` of the running test:

```go
It("writes the file", func() {
    dir := This().TempDir()
    This().Setenv("HOME", dir)
    ...
})
```

Inside `BeforeAll` and `AfterAll`, `This()` is the `T` of the enclosing scope.

A failure is reported at the line of the `Expect` chain. In a helper function of your own, call `This().Helper()` to report the line of its caller instead.

## Named groups

`Group` puts a test, or everything in a `Describe`, in one or more named groups:

```go
It("charges the card", func() { ... }).Group("payments", "slow")

Describe("checkout", func() { ... }).Group("payments")
```

```sh
gest --group=payments --exclude-group=slow
```

## Choosing which tests run

With the [`gest` command](cli.md):

```sh
gest --filter "starts empty"          # tests whose name matches
gest --exclude-filter "with two apples"
gest --group=payments
gest --todos                          # only list what is still to be written
```

The name a filter is matched against is the one `gest` prints, such as `TestCart › with two apples › it adds up the total`. The filter is a regular expression that ignores case, as in Pest. A test function that is left with no tests is not shown.

The command sets environment variables that the library reads, so the same works with plain `go test`:

| Variable | Flag |
|---|---|
| `GEST_FILTER` | `--filter` |
| `GEST_EXCLUDE_FILTER` | `--exclude-filter` |
| `GEST_GROUP` | `--group` |
| `GEST_EXCLUDE_GROUP` | `--exclude-group` |
| `GEST_TODOS=1` | `--todos` |

```sh
GEST_FILTER="starts empty" go test ./cart
```

These choose among tests written with gest. An ordinary `func TestXxx` without a `Suite` still runs; leave it out with `-run` or `-skip`.

Tests are subtests too, so `-run` of `go test` selects them as well. `go test` writes spaces in names as underscores:

```sh
go test -run 'TestCart/it_starts_empty' ./cart
go test -run 'TestCart/with_two_apples' ./cart   # a whole group
```
