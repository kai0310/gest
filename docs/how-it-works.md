# How it works

## Registering, then running

`defer Suite(t)()` does two things. `Suite(t)` runs at once and opens a suite for the test function. The function it returns is deferred, and runs the suite when the test function returns.

In between, `It`, `Describe` and the hooks only record what you wrote. When the suite runs, each test becomes a subtest with `t.Run`, each `Describe` a subtest that contains them, and each row of a dataset a subtest of its own. That is why everything built on subtests keeps working: `-run`, `-race`, `-cover`, `-count`, `-json`, `t.Parallel()` and the test buttons of editors.

## Finding the test without `t`

`Expect(x)` has no `t`, yet it must fail the right test. Go runs every subtest on a goroutine of its own, so earwig remembers which test runs on which goroutine, and `Expect` looks up the goroutine it is called on.

Go has no public API for the id of a goroutine. earwig reads it from the first line of `runtime.Stack`, as other libraries that need it do. If a future Go version changed that text, the tests of earwig would fail, and a fix would be needed before earwig works with that version.

## Limits

- **Goroutines two levels down, in parallel tests.** A goroutine that the test starts finds its test through the goroutine that created it. A goroutine started by *that* goroutine cannot be traced back when several tests run in parallel. `Expect` then panics with a message that says so. Call `Expect` from the test, or pass the values back to it. When tests run one after another, any goroutine works.
- **Failing off the test goroutine.** A failed expectation calls `t.FailNow`, which only stops the goroutine it runs on. The test is marked as failed, but its own goroutine goes on. This is the same rule as for `t.Fatal`.
- **Goroutines that outlive their test.** When a goroutine is still running after its test has ended and then calls `Expect`, the failure can land on the test that is running at that moment. Wait for your goroutines before the test ends.
- **`defer Suite(t)` with one pair of parentheses.** `It` then finds no open suite and panics with a message that says what to write. A panic ends the whole test binary, so the other tests of the package do not run until it is fixed.
- **`t.Run` inside `It`.** Inside a subtest that you start yourself with `This().Run(...)`, `Expect` would fail the outer test from the wrong goroutine. Use the `t` of that subtest there, or write separate `It`s.
- **Code between the tests.** The body of the test function runs once, before any test. Code written between two `It`s does not run between them.
- **Shared variables.** Tests are closures and share the variables around them. For parallel tests, use [`Let`](writing-tests.md#parallel-tests).
- **`With` and slices.** `With([]int{1, 2})` is one argument. Spread the values, or use `Rows`.
- **Platforms.** The tests of earwig have run on macOS so far. Linux and Windows run in CI; Windows is not verified yet.

## Dot imports and linters

The examples dot-import the package, which is what makes `It(...)` and `Expect(...)` read like Pest.

- **`go vet`** and **staticcheck** accept dot imports in test files.
- **revive** reports them unless the package is allowed. In `revive.toml`:

  ```toml
  [rule.dot-imports]
  arguments = [{ allowedPackages = ["github.com/kai0310/earwig", "github.com/kai0310/earwig/laravel"] }]
  ```

  In `.golangci.yml` of golangci-lint v2, as this repository does:

  ```yaml
  linters:
    settings:
      revive:
        rules:
          - name: dot-imports
            arguments:
              - allowedPackages:
                  - github.com/kai0310/earwig
                  - github.com/kai0310/earwig/laravel
  ```

A dot import brings these names into the test package: `Suite`, `It`, `Test`, `Todo`, `Describe`, `BeforeEach`, `AfterEach`, `BeforeAll`, `AfterAll`, `Expect`, `Expectation`, `Let`, `This`, `Rows`, `Dataset` and `Case`. A declaration of your own with one of these names, at the top level of the same package, does not compile. If that gets in the way, import the package with a name instead:

```go
import e "github.com/kai0310/earwig"

e.It("starts empty", func() {
	e.Expect(c.Items()).ToBeEmpty()
})
```
