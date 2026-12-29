# gest

[Pest](https://pestphp.com/)-style tests for Go.

If you know Pest, you already know how to read this:

**Pest**

```php
beforeEach(function () {
    $this->cart = new Cart();
});

it('starts empty', function () {
    expect($this->cart->items())->toBeEmpty();
});

it('rejects a quantity below one', function (int $quantity) {
    expect(fn () => $this->cart->add('apple', 150, $quantity))
        ->toThrow(InvalidQuantity::class);
})->with([0, -1]);

todo('applies a coupon');
```

**gest**

```go
func TestCart(t *testing.T) {
    defer Suite(t)()

    var c *cart.Cart

    BeforeEach(func() {
        c = cart.New()
    })

    It("starts empty", func() {
        Expect(c.Items()).ToBeEmpty()
    })

    It("rejects a quantity below one", func(quantity int) {
        Expect(c.Add("apple", 150, quantity)).ToMatchError(cart.ErrQuantity)
    }).With(0, -1)

    Todo("applies a coupon")
}
```

The Go side needs one import, `import . "github.com/kai0310/gest"`, and one line per test function, `defer Suite(t)()`.

gest sits on top of `go test`. Every `It` is an ordinary subtest, so `-run`, `-race`, `-cover`, your editor's test buttons and your existing tests all keep working. The library has no dependencies outside the standard library.

It comes with a runner that prints results the way Pest does:

![The gest command runs the tests of a package and shows a failed expectation with the lines around it](docs/demo.gif)

When a test fails, it shows the difference and the line:

```
   FAILED  example.com/shop/user TestUser › it shows a diff
      user_test.go:29: expected the value to equal the wanted one (- want, + got)
            user.User{
              Name: "Hanako Yamada",
          -   Email: "taro@example.com",
          +   Email: "hanako@example.com",
            }

      28 │         want := User{Name: "Hanako Yamada", Email: "taro@example.com"}
  ➜   29 │         Expect(got).ToEqual(want)
      30 │     })
```

> [!NOTE]
> gest was called earwig until v0.1.0. The name follows Jest and Pest, with the G of Go.
>
> gest is at v0. The API may still change before v1. It is an independent project, not affiliated with Pest or Laravel.

The `gest` command takes the flags you know from Pest, such as `-p`, `--filter`, `--bail`, `--coverage --min=80` and `--profile`. See [the runner](docs/cli.md#flags).

## Install

Requires Go 1.25 or later.

```sh
go get github.com/kai0310/gest
go install github.com/kai0310/gest/cmd/gest@latest   # the runner, optional
```

## From Pest to gest

| Pest | gest |
|---|---|
| `it()` / `test()` / `describe()` | `It()` / `Test()` / `Describe()` |
| `beforeEach()` / `afterEach()` / `beforeAll()` / `afterAll()` | `BeforeEach()` / `AfterEach()` / `BeforeAll()` / `AfterAll()` |
| `expect($x)->toBe(1)->not->toBe(2)` | `Expect(x).ToBe(1).Not.ToBe(2)` |
| `expect($x)->toBe(1)->and($y)->toBe(2)` | `Expect(x).ToBe(1).And(y).ToBe(2)` |
| `expect($xs)->each(fn ($x) => ...)` | `Expect(xs).Each(func(x *Expectation[any]) { ... })` |
| `->with(['a', 'b'])` | `.With("a", "b")` |
| `->with([[1, 2], [3, 4]])` | `.With(Rows{{1, 2}, {3, 4}})` |
| `->with(['name' => [1, 2]])` | `.With(Dataset{"name": {1, 2}})` |
| `->skip('reason')` / `->only()` / `->todo()` | `.Skip("reason")` / `.Only()` / `.Todo()` |
| `->skip($condition, 'reason')` | `.SkipIf(condition, "reason")` |
| `->throws('message')` / `->toThrow('message')` | `.Throws("message")` / `.ToThrow("message")` (they catch a panic) |
| `$this` | `This()`, the running `*testing.T` |

Two things differ because of Go:

- Names start with a capital letter, as every exported Go name does.
- Tests live in a `func TestXxx(t *testing.T)` whose first line is `defer Suite(t)()`. That is what lets `go test -run TestCart` and your editor find them.

## Documentation

- [Writing tests](docs/writing-tests.md): suites, hooks, datasets, skipping, parallel tests
- [Expectations](docs/expectations.md): every `To…` method
- [The runner](docs/cli.md): `gest`, coverage, CI
- [Laravel Go](docs/laravel.md): `Get("/")`, `ActingAs(&user)`, factories and database assertions, and `laravel test`
- [Coming from Pest](docs/coming-from-pest.md): what maps to what, and what does not exist
- [How it works](docs/how-it-works.md): the design, its limits, and linter settings
- API reference: [pkg.go.dev/github.com/kai0310/gest](https://pkg.go.dev/github.com/kai0310/gest)

[日本語の README](README.ja.md)

## Laravel Go

With the `laravel` package, a test of a [Laravel Go](https://go.laravel.com) application reads like Pest's Laravel plugin:

```go
import (
    . "github.com/kai0310/gest"
    . "github.com/kai0310/gest/laravel"
)

func TestDashboard(t *testing.T) {
    defer Suite(t)()

    It("redirects guests", func() {
        Get("/dashboard").AssertRedirect("/login")
    })

    It("greets the user", func() {
        user := Create(factories.User)

        ActingAs(&user)

        Get("/dashboard").AssertOK().AssertSee(user.Name)
    })
}
```

It is a module of its own, because Laravel Go needs Go 1.27. See [Laravel Go](docs/laravel.md).

## Good to know

- `Expect` takes no `t`. gest finds the running test from the goroutine it is called on. This works in the test, in hooks and in goroutines the test starts. The few cases where it cannot work are listed in [How it works](docs/how-it-works.md#limits).
- A failed expectation stops the test, like `t.Fatal`.
- Tests share the variables around them, as closures do. Tests marked `.Parallel()` should take their values from [`Let`](docs/writing-tests.md#parallel-tests) instead.
- The tests have run on macOS only so far. Linux and Windows run in CI.

## Contributing

Bug reports and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
