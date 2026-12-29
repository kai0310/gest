# Laravel Go

`github.com/kai0310/gest/laravel` wraps [`laraveltest`](https://pkg.go.dev/go.laravel.com/laraveltest), the testing package of [Laravel Go](https://go.laravel.com), so that a test does not have to pass a client around.

```sh
go get github.com/kai0310/gest/laravel
```

It is a module of its own and needs Go 1.27, like Laravel Go itself.

## Quick start in a new application

These steps were run against an application made by `laravel new` with Laravel Go v0.7.0.

```sh
laravel new example-app --go
cd example-app
go get github.com/kai0310/gest github.com/kai0310/gest/laravel
```

A new application already has `tests.New` in `tests/tests.go`, which builds the application for a test. Tell gest to use it, once for the package:

```go
// tests/feature/pest_test.go
package feature_test

import (
    "testing"

    "go.laravel.com/laraveltest"

    . "github.com/kai0310/gest/laravel"

    "app/tests"
)

func init() {
    Uses(func(t *testing.T) *laraveltest.Client {
        return tests.New(t)
    })
}
```

Then write a test. This one covers what the two tests of a new application check, so delete `tests/feature/api_test.go` and replace `tests/feature/welcome_test.go` with it:

```go
package feature_test

import (
    "testing"

    laravel "go.laravel.com"

    . "github.com/kai0310/gest"
    . "github.com/kai0310/gest/laravel"
)

func TestWelcome(t *testing.T) {
    defer Suite(t)()

    It("renders the welcome page", func() {
        Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
    })

    It("reports the version of Laravel", func() {
        Get("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
    })

    It("answers unknown pages with 404", func(path string) {
        Get(path).AssertNotFound()
    }).With("/missing", "/nope")
}
```

Run it with `go test`, or with the gest command:

```sh
go install github.com/kai0310/gest/cmd/gest@latest
gest ./tests/...
```

```
   PASS  app/tests/feature
  ✓ TestWelcome › it renders the welcome page 0.01s
  ✓ TestWelcome › it reports the version of Laravel
  ✓ TestWelcome › it answers unknown pages with 404 with ("/missing") 0.01s
  ✓ TestWelcome › it answers unknown pages with 404 with ("/nope") 0.01s

  Tests:    4 passed
```

The tests of a new application use the database that `DATABASE_URL` in `.env` names, PostgreSQL by default, so it has to be running. That is the same for tests written without gest. gest tests and ordinary tests can live in the same package, so you can move over one file at a time.

## Setup

Say once per test package how the application is built. This is the counterpart of `tests/Pest.php`:

```go
// pest_test.go
package feature_test

import (
    "testing"

    "go.laravel.com/laraveltest"

    . "github.com/kai0310/gest/laravel"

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

    . "github.com/kai0310/gest"
    . "github.com/kai0310/gest/laravel"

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

## The `test` command

`php artisan test` has a counterpart. Add the command to your application, in `commands/commands.go`:

```go
package commands

import (
    laravel "go.laravel.com"

    "github.com/kai0310/gest/laravel/command"
)

var All = []laravel.Command{
    &command.Test{},
}
```

```sh
laravel test
laravel test --parallel
laravel test --filter "welcome page" ./tests/feature
laravel test --coverage --min=80
laravel help test
```

It prints what the [`gest` command](cli.md) prints and takes [the same flags](cli.md#flags). Flags of `go test` go after `--`, because Laravel Go refuses flags a command does not declare:

```sh
laravel test ./tests/... -- -race -run TestWelcome
```

If Laravel Go ever gets a `test` command of its own, an application with both will not start; remove this one from the list then.

The command runs `go test`, so it needs the Go command and the source of the application. It is for development and CI. In a deployed binary without Go it says so and exits.

## Good to know

- **Failures point at your line.** The functions that assert, such as `AssertDatabaseHas`, report the line of the test that called them.
- **`AfterEach`** runs while the application is still open, so it can assert on the database.
- **`BeforeAll` and `AfterAll`** have an application of their own, which lives as long as their scope. Tests do not see what such a hook writes to the database with `RefreshDatabase`. Create models in `BeforeEach`.
- **Parallel tests** each have their own application. Whether they can share a database depends on the driver; see the documentation of `laraveltest.RefreshDatabase`.
- **Names.** Dot-importing brings short names such as `Get`, `Post`, `Delete`, `Create` and `Make` into your test package. A function of your own with the same name in that package does not compile. Use a named import there: `lt.Get("/")`.
