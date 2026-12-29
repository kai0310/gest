// Package gest lets you write Go tests in the style of Pest.
//
// Dot-import the package and start each test function with defer Suite(t)():
//
//	func TestCart(t *testing.T) {
//		defer Suite(t)()
//
//		It("starts empty", func() {
//			Expect(cart.New().Items()).ToBeEmpty()
//		})
//	}
//
// It, Test and Describe only register tests. They run, in order, when the test
// function returns. Every test is an ordinary subtest, so go test flags such
// as -run, -race and -cover, and editor integrations, keep working.
package gest

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// group is the scope of hooks: a whole Suite, or one Describe.
type group struct {
	parent                                     *group
	cases                                      []*Case
	beforeAll, beforeEach, afterEach, afterAll []func()
}

// misuse is a mistake in how the package is used. It is reported as a test
// failure together with the line that made it.
type misuse struct{ message string }

func (m misuse) Error() string { return m.message }

var (
	packagePath = reflect.TypeFor[Case]().PkgPath()
	// own lists the packages whose frames are not the caller's.
	own = []string{packagePath + ".", packagePath + "/laravel."}
)

func misused(format string, args ...any) misuse {
	at := ""
	for skip := 1; ; skip++ {
		pc, file, line, ok := runtime.Caller(skip)
		if !ok {
			break
		}
		name := runtime.FuncForPC(pc).Name()
		if !slices.ContainsFunc(own, func(prefix string) bool { return strings.HasPrefix(name, prefix) }) {
			at = fmt.Sprintf("%s:%d: ", filepath.Base(file), line)

			break
		}
	}

	return misuse{at + fmt.Sprintf(format, args...)}
}

// Suite opens a suite for the test function t belongs to and returns the
// function that runs it. Always use it as the first statement:
//
//	defer Suite(t)()
//
// Tests and hooks registered after that line run when the test function
// returns.
func Suite(t *testing.T) func() {
	id := goroutineID()
	if _, open := defining.Load(id); open {
		fail(t, misused("Suite is already open in this test function").message)
	}
	root := &group{}
	defining.Store(id, root)

	ran := false
	t.Cleanup(func() {
		if !ran {
			defining.Delete(id)
			fmt.Fprintln(t.Output(), "gest: no tests ran; write defer Suite(t)() with both pairs of parentheses")
			t.Fail()
		}
	})

	return func() {
		ran = true
		defining.Delete(id)
		if thrown := recover(); thrown != nil {
			m, ok := thrown.(misuse)
			if !ok {
				panic(thrown)
			}
			fail(t, m.message)
		}
		if t.Failed() || t.Skipped() {
			return
		}
		if len(root.cases) == 0 {
			fail(t, "no tests are defined; write defer Suite(t)() before them")
		}
		if s := selected(); s.active() {
			root.narrow(s, t.Name(), Case{})
			if len(root.cases) == 0 {
				skip(t, notSelected)
			}
		}
		only := root.marked(Case{})
		if ci := os.Getenv("CI"); only && ci != "" && ci != "false" {
			fail(t, "Only() must not be left in tests that run on CI")
		}
		root.run(t, Case{}, only)
	}
}

// fail and skip write the reason themselves instead of calling t.Fatal or
// t.Skip, which would prefix it with a line of this package.
func fail(t *testing.T, message string) {
	fmt.Fprintln(t.Output(), message)
	t.FailNow()
}

func skip(t *testing.T, reason string) {
	fmt.Fprintln(t.Output(), reason)
	t.SkipNow()
}

// current returns the group that is being defined on this goroutine.
func current(name string) *group {
	if g, ok := defining.Load(goroutineID()); ok {
		return g.(*group)
	}
	if s := running(); s != nil {
		fail(s.t, misused("%s cannot be used while a test is running", name).message)
	}
	panic(misused("%s needs defer Suite(t)() at the top of the test function", name))
}

// It registers a test named "it <name>".
//
// body is a func without results. Its parameters are filled by [Case.With].
// Without a body the test is reported as a todo.
func It(name string, body ...any) *Case { return register("It", "it "+name, body) }

// Test is like [It], but uses name as it is.
func Test(name string, body ...any) *Case { return register("Test", name, body) }

// Todo registers a test that is still to be written.
func Todo(name string) *Case { return register("Todo", name, nil) }

func register(kind, name string, body []any) *Case {
	g := current(kind)
	c := &Case{name: name}
	switch len(body) {
	case 0:
		c.Todo()
	case 1:
		c.body = reflect.ValueOf(body[0])
		if c.body.Kind() != reflect.Func || c.body.IsNil() || c.body.Type().NumOut() > 0 || c.body.Type().IsVariadic() {
			panic(misused("%s needs a func without results, not %T", kind, body[0]))
		}
	default:
		panic(misused("%s takes one func", kind))
	}
	g.cases = append(g.cases, c)

	return c
}

// Describe groups related tests. Hooks registered inside define apply only to
// the tests inside it.
func Describe(name string, define func()) *Case {
	outer, id := current("Describe"), goroutineID()
	c := &Case{name: name, group: &group{parent: outer}}
	outer.cases = append(outer.cases, c)
	defining.Store(id, c.group)
	defer defining.Store(id, outer)
	define()

	return c
}

// BeforeEach runs hook before every test in the current scope, outermost
// scope first.
func BeforeEach(hook func()) {
	g := current("BeforeEach")
	g.beforeEach = append(g.beforeEach, hook)
}

// AfterEach runs hook after every test in the current scope, innermost scope
// first, even when the test failed.
func AfterEach(hook func()) {
	g := current("AfterEach")
	g.afterEach = append(g.afterEach, hook)
}

// BeforeAll runs hook once, before the first test of the current scope. It
// does not run when every test of the scope is skipped.
func BeforeAll(hook func()) {
	g := current("BeforeAll")
	g.beforeAll = append(g.beforeAll, hook)
}

// AfterAll runs hook once, after the last test of the current scope.
func AfterAll(hook func()) {
	g := current("AfterAll")
	g.afterAll = append(g.afterAll, hook)
}
