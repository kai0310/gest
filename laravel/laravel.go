// Package laravel lets you test a Laravel Go application the way Pest's
// Laravel plugin does: Get("/dashboard").AssertOK() instead of passing a
// client around.
//
// Say once per test package how to build the application, as tests/Pest.php
// does in Pest:
//
//	func init() {
//		Uses(func(t *testing.T) *laraveltest.Client {
//			return laraveltest.New(t, bootstrap.Options(), laraveltest.RefreshDatabase)
//		})
//	}
//
// Every test gets an application of its own, built the first time the test
// uses it and closed when the test ends.
package laravel

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"github.com/kai0310/earwig"
)

var build func(t *testing.T) *laraveltest.Client

type holder struct{ client *laraveltest.Client }

var current = earwig.Let(func() *holder {
	if build == nil {
		t := earwig.This()
		fmt.Fprintln(t.Output(), "laravel: call Uses in an init function of the test package")
		t.FailNow()
	}

	return &holder{build(earwig.This())}
})

// Uses sets how the application of each test is built. Call it once, from an
// init function of the test package.
func Uses(newClient func(t *testing.T) *laraveltest.Client) { build = newClient }

// App returns the client of the running test. Use it for anything this
// package has no function for.
//
// Inside BeforeAll and AfterAll it is a separate application that lives as
// long as the group, so tests do not see what such a hook writes with
// RefreshDatabase.
func App() *laraveltest.Client { return current().client }

// Using replaces the client for the rest of the test, for example with one
// that App().WithoutRedirects() returns.
func Using(client *laraveltest.Client) *laraveltest.Client {
	current().client = client

	return client
}

// ActingAs makes the rest of the test run as user.
func ActingAs[U auth.Authenticatable](user *U) *laraveltest.Client {
	return Using(App().ActingAs(user))
}

// WithHeader sends the header with every later request of the test.
func WithHeader(key, value string) *laraveltest.Client { return Using(App().WithHeader(key, value)) }

// WithToken sends the bearer token with every later request of the test.
func WithToken(token string) *laraveltest.Client { return Using(App().WithToken(token)) }

// WithCookie sends the cookie with every later request of the test.
func WithCookie(name, value string) *laraveltest.Client { return Using(App().WithCookie(name, value)) }

// Get sends a GET request.
func Get(path string) *webtest.Response { return App().Get(path) }

// GetJSON sends a GET request that asks for JSON.
func GetJSON(path string) *webtest.Response { return App().GetJSON(path) }

// Head sends a HEAD request.
func Head(path string) *webtest.Response { return App().Head(path) }

// Post sends a POST request with a form.
func Post(path string, form url.Values) *webtest.Response { return App().Post(path, form) }

// PostJSON sends a POST request with a JSON body.
func PostJSON(path string, body any) *webtest.Response { return App().PostJSON(path, body) }

// Put sends a PUT request with a form.
func Put(path string, form url.Values) *webtest.Response { return App().Put(path, form) }

// PutJSON sends a PUT request with a JSON body.
func PutJSON(path string, body any) *webtest.Response { return App().PutJSON(path, body) }

// Patch sends a PATCH request with a form.
func Patch(path string, form url.Values) *webtest.Response { return App().Patch(path, form) }

// PatchJSON sends a PATCH request with a JSON body.
func PatchJSON(path string, body any) *webtest.Response { return App().PatchJSON(path, body) }

// Delete sends a DELETE request.
func Delete(path string) *webtest.Response { return App().Delete(path) }

// DeleteJSON sends a DELETE request, with a JSON body when one is given.
func DeleteJSON(path string, body ...any) *webtest.Response {
	return App().DeleteJSON(path, body...)
}

// Command runs a console command of the application.
func Command(line string, options ...laraveltest.CommandOption) *laraveltest.CommandResult {
	earwig.This().Helper()

	return App().Command(line, options...)
}

// Create builds a model with the factory and inserts it.
func Create[M any](f *factory.Factory[M], states ...func(m *M)) M {
	earwig.This().Helper()

	return App().Create(f, states...)
}

// CreateMany builds count models with the factory and inserts them.
func CreateMany[M any](count int, f *factory.Factory[M], states ...func(m *M)) []M {
	earwig.This().Helper()

	return App().CreateMany(count, f, states...)
}

// Make builds a model with the factory without inserting it.
func Make[M any](f *factory.Factory[M], states ...func(m *M)) M { return App().Make(f, states...) }

// Find returns the model with the primary key.
func Find[M any](key any) M {
	earwig.This().Helper()

	return App().Find[M](key)
}

// Refresh loads the model again.
func Refresh[M any](m *M) {
	earwig.This().Helper()

	App().Refresh(m)
}

// Seed runs the named seeders, or all of them.
func Seed(names ...string) *laraveltest.Client {
	earwig.This().Helper()

	return App().Seed(names...)
}

// AssertDatabaseHas fails the test unless the table has a row with the values.
func AssertDatabaseHas(table string, values db.Values) {
	earwig.This().Helper()

	App().AssertDatabaseHas(table, values)
}

// AssertDatabaseMissing fails the test when the table has a row with the values.
func AssertDatabaseMissing(table string, values db.Values) {
	earwig.This().Helper()

	App().AssertDatabaseMissing(table, values)
}

// AssertDatabaseCount fails the test unless the table has count rows.
func AssertDatabaseCount(table string, count int) {
	earwig.This().Helper()

	App().AssertDatabaseCount(table, count)
}

// AssertDatabaseEmpty fails the test unless the table has no rows.
func AssertDatabaseEmpty(table string) {
	earwig.This().Helper()

	App().AssertDatabaseEmpty(table)
}

// AssertModelExists fails the test unless the model has a row.
func AssertModelExists[M any](m *M) {
	earwig.This().Helper()

	App().AssertModelExists(m)
}

// AssertModelMissing fails the test when the model has a row.
func AssertModelMissing[M any](m *M) {
	earwig.This().Helper()

	App().AssertModelMissing(m)
}

// TravelTo sets the clock of the application to t and stops it there.
func TravelTo(t time.Time) *laraveltest.Client { return App().TravelTo(t) }

// Travel moves the clock of the application forward by d and stops it there.
func Travel(d time.Duration) *laraveltest.Client { return App().Travel(d) }

// TravelBack sets the clock of the application back to the real time.
func TravelBack() *laraveltest.Client { return App().TravelBack() }

// Freeze stops the clock of the application.
func Freeze() *laraveltest.Client { return App().Freeze() }
