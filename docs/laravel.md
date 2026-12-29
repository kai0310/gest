# Laravel Go

`github.com/kai0310/earwig/laravel` wraps [`laraveltest`](https://pkg.go.dev/go.laravel.com/laraveltest), the testing package of [Laravel Go](https://go.laravel.com), so that a test does not have to pass a client around.

```sh
go get github.com/kai0310/earwig/laravel
```

It is a module of its own and needs Go 1.27, like Laravel Go itself.

## Setup

Say once per test package how the application is built. This is the counterpart of `tests/Pest.php`:

```go
// pest_test.go
package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	. "github.com/kai0310/earwig/laravel"

	"app/bootstrap"
)

func init() {
	Uses(func(t *testing.T) *laraveltest.Client {
		return laraveltest.New(t, bootstrap.Options(), laraveltest.RefreshDatabase)
	})
}
```

## Tests

```go
package feature_test

import (
	"testing"

	"go.laravel.com/db"

	. "github.com/kai0310/earwig"
	. "github.com/kai0310/earwig/laravel"

	"app/database/factories"
)

func TestFlights(t *testing.T) {
	defer Suite(t)()

	It("redirects guests", func() {
		Get("/flights").AssertRedirect("/login")
	})

	It("books a flight", func() {
		user := Create(factories.User)

		ActingAs(&user)

		PostJSON("/flights", map[string]string{"name": "LAX"}).AssertNoContent()

		AssertDatabaseHas("flights", db.Values{"name": "LAX"})
	})
}
```

Every test gets an application of its own. It is built the first time the test uses it and closed when the test ends, so a login, a header or a moved clock never reaches the next test. With `laraveltest.RefreshDatabase`, what a test writes is rolled back too.

## Functions

| | |
|---|---|
| Requests | `Get`, `GetJSON`, `Head`, `Post`, `PostJSON`, `Put`, `PutJSON`, `Patch`, `PatchJSON`, `Delete`, `DeleteJSON` |
| For the rest of the test | `ActingAs(&user)`, `WithHeader(key, value)`, `WithToken(token)`, `WithCookie(name, value)` |
| Models | `Create`, `CreateMany`, `Make`, `Find`, `Refresh`, `Seed` |
| Database | `AssertDatabaseHas`, `AssertDatabaseMissing`, `AssertDatabaseCount`, `AssertDatabaseEmpty`, `AssertModelExists`, `AssertModelMissing` |
| Time | `TravelTo`, `Travel`, `TravelBack`, `Freeze` |
| Console | `Command("posts:prune --days=90")` |

The request functions return a [`*webtest.Response`](https://pkg.go.dev/go.laravel.com/webtest#Response), with all of its `Assert…` methods.

For everything else, `App()` returns the [`*laraveltest.Client`](https://pkg.go.dev/go.laravel.com/laraveltest#Client) of the running test:

```go
App().AssertNothingReported()
link := App().SignedRoute("invitations.accept", invitation.ID)
```

Some methods of the client return a changed copy instead of changing the client, for example `WithoutRedirects()`. Keep such a copy for the rest of the test with `Using`:

```go
Using(App().WithoutRedirects())

Get("/old").AssertStatus(301)
```

Fakes such as `mailtest.New` take the client:

```go
mails := mailtest.New(App())
```

## Good to know

- **Failures point at your line.** The functions that assert, such as `AssertDatabaseHas`, report the line of the test that called them.
- **`AfterEach`** runs while the application is still open, so it can assert on the database.
- **`BeforeAll` and `AfterAll`** have an application of their own, which lives as long as their scope. Tests do not see what such a hook writes to the database with `RefreshDatabase`. Create models in `BeforeEach`.
- **Parallel tests** each have their own application. Whether they can share a database depends on the driver; see the documentation of `laraveltest.RefreshDatabase`.
- **Names.** Dot-importing brings short names such as `Get`, `Post`, `Delete`, `Create` and `Make` into your test package. A function of your own with the same name in that package does not compile. Use a named import there: `lt.Get("/")`.
