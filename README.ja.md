# gest

[Pest](https://pestphp.com/) のように書ける、Go のテスト用ライブラリです。[English](README.md)

```go
import . "github.com/kai0310/gest"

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

`go test` の上に乗るだけなので、`It` は普通のサブテストになります。`-run`・`-race`・`-cover`・エディタの実行ボタンはそのまま使え、既存のテストとも混ぜられます。本体が使うのは標準ライブラリだけです。

結果を Pest のように表示するコマンドも付いています。

```
   PASS  github.com/kai0310/gest/examples/cart
  ✓ TestCart › it starts empty
  ✓ TestCart › with two apples › it adds up the total
  … TestCart › applies a coupon → TODO

  Tests:    1 todo, 2 passed
  Duration: 0.17s
```

> [!NOTE]
> まだ v0 です。v1 までに API が変わることがあります。

## 導入

Go 1.25 以上が必要です。

```sh
go get github.com/kai0310/gest
go install github.com/kai0310/gest/cmd/gest@latest   # コマンド（なくても使えます）
```

## Pest との対応

| Pest | gest |
|---|---|
| `it()` / `test()` / `describe()` | `It()` / `Test()` / `Describe()` |
| `beforeEach()` / `afterEach()` / `beforeAll()` / `afterAll()` | `BeforeEach()` / `AfterEach()` / `BeforeAll()` / `AfterAll()` |
| `expect($x)->toBe(1)->not->toBe(2)` | `Expect(x).ToBe(1).Not.ToBe(2)` |
| `expect($x)->toBe(1)->and($y)->toBe(2)` | `Expect(x).ToBe(1).And(y).ToBe(2)` |
| `expect($xs)->each(fn ($x) => ...)` | `Expect(xs).Each(func(x *Expectation[any]) { ... })` |
| `->with(['a', 'b'])` | `.With("a", "b")` |
| `->with([[1, 2], [3, 4]])` | `.With(Rows{{1, 2}, {3, 4}})` |
| `->with(['名前' => [1, 2]])` | `.With(Dataset{"名前": {1, 2}})` |
| `->skip('理由')` / `->only()` / `->todo()` | `.Skip("理由")` / `.Only()` / `.Todo()` |
| `->skip($条件, '理由')` | `.SkipIf(条件, "理由")` |
| `->throws('内容')` / `->toThrow('内容')` | `.Throws("内容")` / `.ToThrow("内容")`（panic を確かめる） |
| `$this` | `This()`（いまの `*testing.T`） |

Go の決まりで、Pest と違う点が 2 つあります。

- 名前は大文字で始まります。
- テストは `func TestXxx(t *testing.T)` の中に書き、最初の行を `defer Suite(t)()` にします。これで `go test -run TestCart` やエディタから実行できます。

## 文書

くわしい文書は英語です。

- [テストの書き方](docs/writing-tests.md): フック、データセット、スキップ、並行実行
- [検証](docs/expectations.md): `To…` の一覧
- [コマンド](docs/cli.md): `gest`、カバレッジ、CI
- [Laravel Go](docs/laravel.md): `Get("/")`、`ActingAs(&user)`、factory、DB の検証
- [Pest から来た人へ](docs/coming-from-pest.md)
- [仕組みと制限](docs/how-it-works.md)

## 知っておくこと

- `Expect` に `t` は渡しません。呼ばれた goroutine から、動いているテストを見つけます。テストの中、フックの中、テストが始めた goroutine の中で使えます。使えない場合は[仕組みと制限](docs/how-it-works.md#limits)にまとめています。
- 検証に失敗すると、`t.Fatal` と同じく、そのテストはそこで止まります。
- テストどうしは、まわりの変数を共有します。`.Parallel()` を付けるテストでは、[`Let`](docs/writing-tests.md#parallel-tests) でテストごとの値にしてください。
- これまでテストを動かしたのは macOS だけです。Linux と Windows は CI で動かします。

## ライセンス

[MIT](LICENSE)
