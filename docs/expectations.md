# Expectations

```go
Expect(value).ToBe(want)
```

An expectation that does not hold fails the test and stops it, like `t.Fatal`.

- [Chaining](#chaining)
- [Equality](#equality)
- [Truth, nil and zero](#truth-nil-and-zero)
- [Order](#order)
- [Size](#size)
- [Contents](#contents)
- [Strings](#strings)
- [Errors and panics](#errors-and-panics)
- [Your own condition](#your-own-condition)
- [Types](#types)

## Chaining

Checks chain. `Not` negates the next check, and only that one:

```go
Expect(total).ToBeGreaterThan(0).Not.ToBe(300).ToBeLessThan(1000)
```

`And` goes on with another value:

```go
Expect(c.Total()).ToBe(300).And(c.Items()).ToHaveKey("apple")
```

`Each` checks every element of a slice or array, or every value of a map:

```go
Expect(prices).Each(func(price *Expectation[any]) {
    price.ToBeGreaterThan(0)
})
```

## Equality

| | Holds when |
|---|---|
| `ToBe(want)` | the value `== want`. For values that `==` cannot compare (slices, maps), it fails and tells you to use `ToEqual`. |
| `ToEqual(want)` | the value is deeply equal to `want` (`reflect.DeepEqual`). |
| `ToBeIn(options)` | the value is deeply equal to one element of the slice `options`. |

Two `time.Time` values are equal when they are the same instant, also in `ToBeIn`, `ToContain` and `ToHaveProperty`. A time inside a struct or a slice is compared as `reflect.DeepEqual` does, which also looks at its location.

Pointers are equal with `ToBe` only when they point to the same thing. `ToEqual` compares what they point to.

`ToEqual` is strict about nil: a nil slice is not equal to an empty slice. Use `ToBeEmpty` when either will do.

When two values with several lines differ, the failure shows a diff:

```
expected the value to equal the wanted one (- want, + got)
  user.User{
    Name: "Hanako Yamada",
-   Email: "taro@example.com",
+   Email: "hanako@example.com",
  }
```

## Truth, nil and zero

| | Holds when |
|---|---|
| `ToBeTrue()` / `ToBeFalse()` | a boolean is `true` / `false` |
| `ToBeNil()` | the value is nil. An interface that holds a nil pointer counts as nil. |
| `ToBeZero()` | the value is the zero value of its type |

`Expect(err).ToBeNil()` is the usual way to say that nothing went wrong.

## Order

For numbers, strings and `time.Time`:

| | Holds when |
|---|---|
| `ToBeGreaterThan(want)` | value > want |
| `ToBeGreaterThanOrEqual(want)` | value ≥ want |
| `ToBeLessThan(want)` | value < want |
| `ToBeLessThanOrEqual(want)` | value ≤ want |
| `ToBeBetween(low, high)` | low ≤ value ≤ high |

`time.Duration` is a number, so `Expect(elapsed).ToBeLessThan(time.Second)` works. A comparison with NaN never holds.

## Size

| | Holds when |
|---|---|
| `ToBeEmpty()` | a string, slice, array, map or channel has no elements |
| `ToHaveCount(n)` | a slice, array, map or channel has `n` elements |
| `ToHaveLength(n)` | a string has `n` characters, or a slice, array, map or channel has `n` elements |

`ToHaveLength` counts characters, not bytes: `Expect("日本語").ToHaveLength(3)` holds.

## Contents

| | Holds when |
|---|---|
| `ToContain(values...)` | a string contains every value as a substring, or a slice, array or the values of a map contain every value |
| `ToHaveKey(key)` | a map has the key |
| `ToHaveKeys(keys...)` | a map has every key |
| `ToHaveProperty(name)` | a struct, or a pointer to one, has an exported field with that name |
| `ToHaveProperty(name, value)` | that field is deeply equal to `value` |

With `Not`, `ToContain` and `ToHaveKeys` hold when *none* of the values is there:

```go
Expect(output).Not.ToContain("panic", "error")
```

## Strings

| | Holds when |
|---|---|
| `ToStartWith(prefix)` | the string starts with `prefix` |
| `ToEndWith(suffix)` | the string ends with `suffix` |
| `ToMatch(pattern)` | the string matches the [regular expression](https://pkg.go.dev/regexp/syntax) |
| `ToContain(parts...)` | the string contains every part |

## Errors and panics

| | Holds when |
|---|---|
| `ToMatchError(target)` | the value is an error that `errors.Is` matches with `target` |
| `ToThrow()` | a func without parameters panics |
| `ToThrow("message")` | it panics, and the message of the panic contains the string |
| `ToThrow(target)` | it panics with an error that `errors.Is` matches with `target` |

```go
Expect(c.Add("apple", 150, 0)).ToMatchError(cart.ErrQuantity)

Expect(func() { cart.MustAdd("apple", -1) }).ToThrow("price")
```

Go reports most failures as returned errors, so `ToMatchError` is what you will use most. `ToThrow` is for code that panics.

## Your own condition

```go
Expect(n).ToSatisfy("is even", func(n int) bool { return n%2 == 0 })
```

The description is shown when the check fails.

## Types

`Expect` is generic, so the compiler checks what it can:

```go
Expect(c.Total()).ToBe("300")   // does not compile: Total is an int
```

Checks that take any value, such as `ToContain` and `ToHaveKey`, are checked when the test runs. A value that can never be found because of its type, like a string in a `[]int`, fails the test even with `Not`, because it is a mistake in the test.

After `And` and inside `Each`, the value is held as `any`. There, a number or a string of another type passes as long as the value is the same, so that constants work: `Expect(x).And(int64(3)).ToBe(3)` holds, and so does `.And(5).ToBeGreaterThan(4.5)`.
