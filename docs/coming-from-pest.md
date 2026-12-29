# Coming from Pest

## The same test in Pest and gest

```php
beforeEach(function () {
    $this->cart = new Cart;
});

it('starts empty', function () {
    expect($this->cart->items)->toBeEmpty();
});

it('adds', function (int $a, int $b, int $sum) {
    expect($a + $b)->toBe($sum)->not->toBe(0);
})->with([
    [1, 2, 3],
    [2, 3, 5],
]);

describe('with two apples', function () {
    beforeEach(fn () => $this->cart->add('apple', 150, 2));

    it('adds up the total', function () {
        expect($this->cart->total)->toBe(300);
    });
});

it('applies a coupon')->todo();
```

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

    It("adds", func(a, b, sum int) {
        Expect(a + b).ToBe(sum).Not.ToBe(0)
    }).With(Rows{
        {1, 2, 3},
        {2, 3, 5},
    })

    Describe("with two apples", func() {
        BeforeEach(func() { c.Add("apple", 150, 2) })

        It("adds up the total", func() {
            Expect(c.Total()).ToBe(300)
        })
    })

    It("applies a coupon").Todo()
}
```

## What changes

| In Pest | In gest | Why |
|---|---|---|
| A file is a suite | A `func TestXxx(t *testing.T)` that starts with `defer Suite(t)()` is a suite | `go test` only runs functions with that name |
| `$this->cart` | A variable declared in the test function, or [`Let`](writing-tests.md#parallel-tests) for parallel tests | Go has no dynamic properties |
| `$this` for the test case | `This()`, the `*testing.T` | |
| `->not->` | `.Not.` | |
| `toBe` is `===`, `toEqual` is `==` | `ToBe` is `==`, `ToEqual` is `reflect.DeepEqual` | Go's `==` is already strict about types |
| `toThrow`, `->throws()` | `ToThrow`, `.Throws()` catch a panic. Returned errors use `ToMatchError`. | Go returns errors instead of throwing |
| `toBeNull` | `ToBeNil` | |
| `toBeString`, `toBeInt`, `toBeArray`, … | not needed | the compiler knows the types |
| `toHaveCount`, `toHaveLength`, `toContain`, `toHaveKey(s)`, `toHaveProperty`, `toStartWith`, `toEndWith`, `toMatch`, `toBeBetween`, `toBeIn`, `toBeEmpty`, `toBeTrue`, `toBeFalse`, `toBeGreaterThan`, … | the same names, capitalized | |
| `->with('emails')` (shared datasets) | a variable: `var emails = Rows{...}` and `.With(emails)` | |
| `->skip()`, `->only()`, `->todo()` | `.Skip()`, `.Only()`, `.Todo()` | |
| `->repeat(3)` | `go test -count=3` | |
| `./vendor/bin/pest` | `go test ./...` or [`gest`](cli.md) | |
| `->group('payments')` | `.Group("payments")` | |
| `--parallel`, `-p` | `gest -p` is accepted and changes nothing: `go test` runs packages in parallel already. `.Parallel()` runs tests of a package in parallel | A package is Go's unit of isolation, as a process is Pest's |
| `--filter`, `--group`, `--bail`, `--todos`, `--profile`, `--compact`, `--coverage --min=80`, `--shard=1/4`, `--log-junit` | the same flags on [`gest`](cli.md#flags) | |
| `--ci` | `gest --ci` fails when an `Only()` is left behind, where Pest ignores it | A forgotten `Only()` should not pass quietly |
| `php artisan test` | [`laravel test`](laravel.md#the-test-command), for Laravel Go | |
| `tests/Pest.php` with `uses(...)` | [`Uses(...)` in an `init` function](laravel.md#setup), for Laravel Go | |
| `get('/')->assertOk()`, `actingAs($user)` | [`Get("/").AssertOK()`, `ActingAs(&user)`](laravel.md) | |

## Not there

- Snapshot testing
- Architecture testing (`arch()`)
- Mutation testing
- Higher order tests (`it('…')->expect(…)->toBe(…)`)
- Custom expectations (`expect()->extend()`). Write a function that calls `Expect`, or use `ToSatisfy`.
- Watch mode, and `--retry`

The flags of the `pest` command that have no counterpart are listed in [the runner](cli.md#flags-of-pest-that-are-not-there).
