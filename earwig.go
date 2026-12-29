// Package earwig lets you write Go tests in the style of Pest.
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
package earwig

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// Case is a registered test or group. Its methods refine how it runs.
type Case struct {
	name string
	// body is the test function. It is invalid for a test that has none yet.
	body reflect.Value
	// group holds what a Describe contains. It is nil for a test.
	group *group
	rows  []row

	skipped, only, parallel, throws bool

	reason string
	thrown []any
}

// group is the scope of hooks: a whole Suite, or one Describe.
type group struct {
	parent                                     *group
	cases                                      []*Case
	beforeAll, beforeEach, afterEach, afterAll []func()
}

// Rows is a dataset. Each row holds the arguments of one run of the test.
type Rows [][]any

// Dataset is a dataset with named rows. Rows run in the order of their names.
type Dataset map[string][]any

type row struct {
	label string
	args  []any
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
			fmt.Fprintln(t.Output(), "earwig: no tests ran; write defer Suite(t)() with both pairs of parentheses")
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

// With runs the test once for every row of data.
//
// Pass [Rows], a [Dataset], or, for a test with one parameter, the values
// themselves. Any other value, a slice included, is one argument. Calling
// With again combines every row with every new row.
func (c *Case) With(data ...any) *Case {
	c.mustBeTest("With")
	if !c.body.IsValid() {
		return c
	}
	var added []row
	for _, d := range data {
		switch d := d.(type) {
		case Rows:
			for _, args := range d {
				added = append(added, row{args: args})
			}
		case Dataset:
			names := make([]string, 0, len(d))
			for name := range d {
				names = append(names, name)
			}
			slices.Sort(names)
			for _, name := range names {
				added = append(added, row{label: name, args: d[name]})
			}
		default:
			added = append(added, row{args: []any{d}})
		}
	}
	if len(added) == 0 {
		panic(misused("With needs at least one row"))
	}
	for i := range added {
		if added[i].label == "" {
			added[i].label = label(added[i].args)
		}
	}
	if c.rows == nil {
		c.rows = added

		return c
	}
	var product []row
	for _, a := range c.rows {
		for _, b := range added {
			product = append(product, row{label: a.label + " / " + b.label, args: slices.Concat(a.args, b.args)})
		}
	}
	c.rows = product

	return c
}

func label(args []any) string {
	parts := make([]string, len(args))
	for i, arg := range args {
		parts[i] = strings.ReplaceAll(format(arg), "\n", " ")
		if text := []rune(parts[i]); len(text) > 40 {
			parts[i] = string(text[:39]) + "…"
		}
	}

	return "(" + strings.Join(parts, ", ") + ")"
}

// Skip skips the test, or every test of the group.
func (c *Case) Skip(reason ...string) *Case { return c.SkipIf(true, reason...) }

// SkipIf skips the test, or every test of the group, when the condition holds.
func (c *Case) SkipIf(when bool, reason ...string) *Case {
	if when {
		c.skipped, c.reason = true, strings.Join(reason, " ")
	}

	return c
}

// Todo skips the test and reports it as a todo.
func (c *Case) Todo() *Case { return c.Skip("TODO") }

// Only runs just this test, or the tests of this group, within its Suite.
//
// So that it is not left behind, the Suite fails when the CI environment
// variable is set.
func (c *Case) Only() *Case {
	c.only = true

	return c
}

// Parallel runs the test, or each test of the group, in parallel with the
// other parallel tests.
//
// Variables shared with other tests are then shared between goroutines. Use
// [Let] for values that each test needs for itself.
func (c *Case) Parallel() *Case {
	c.parallel = true

	return c
}

// Throws expects the test to panic. See [Expectation.ToThrow] for wants.
func (c *Case) Throws(wants ...any) *Case {
	c.mustBeTest("Throws")
	if err := checkThrown(wants); err != "" {
		panic(misused("%s", err))
	}
	c.throws, c.thrown = true, wants

	return c
}

func (c *Case) mustBeTest(name string) {
	if c.group != nil {
		panic(misused("%s cannot be used on Describe", name))
	}
}

// marked reports whether Only asks for a test that is not skipped anyway.
func (g *group) marked(outer Case) bool {
	return slices.ContainsFunc(g.cases, func(c *Case) bool {
		n := c.inherit(outer)
		if n.group != nil {
			return n.group.marked(n)
		}

		return n.only && !n.skipped
	})
}

// inherit returns the case with what the enclosing groups ask of it.
func (c *Case) inherit(outer Case) Case {
	n := *c
	n.only = n.only || outer.only
	n.parallel = n.parallel || outer.parallel
	if outer.skipped {
		n.skipped, n.reason = true, outer.reason
	}

	return n
}

// runnable reports whether the group has a test that is not skipped.
func (g *group) runnable(outer Case, only bool) bool {
	return slices.ContainsFunc(g.cases, func(c *Case) bool {
		n := c.inherit(outer)
		if n.group != nil {
			return n.group.runnable(n, only)
		}

		return !n.skipped && (n.only || !only)
	})
}

func (g *group) run(t *testing.T, outer Case, only bool) {
	if g.runnable(outer, only) && len(g.beforeAll)+len(g.afterAll) > 0 {
		enter(t, false)
		for _, hook := range g.beforeAll {
			hook()
		}
		// Registered after BeforeAll has run, so that AfterAll runs before
		// the cleanups of what BeforeAll set up, and not at all when
		// BeforeAll failed.
		for _, hook := range slices.Backward(g.afterAll) {
			t.Cleanup(hook)
		}
	}
	for _, c := range g.cases {
		n := c.inherit(outer)
		if n.group != nil {
			t.Run(n.name, func(t *testing.T) { n.group.run(t, n, only) })

			continue
		}
		if n.skipped || only && !n.only || n.rows == nil {
			t.Run(n.name, func(t *testing.T) { g.exec(t, n, nil, only) })

			continue
		}
		for _, r := range n.rows {
			t.Run(n.name+" with "+r.label, func(t *testing.T) { g.exec(t, n, r.args, only) })
		}
	}
}

func (g *group) exec(t *testing.T, c Case, args []any, only bool) {
	if c.skipped {
		skip(t, c.reason)
	}
	if only && !c.only {
		skip(t, "another test is marked with Only()")
	}
	in, problem := arguments(c.body.Type(), args)
	if problem != "" {
		fail(t, problem)
	}
	if c.parallel {
		t.Parallel()
	}
	enter(t, true)

	var chain []*group
	for at := g; at != nil; at = at.parent {
		chain = append(chain, at)
	}
	slices.Reverse(chain)
	for _, at := range chain {
		for _, hook := range at.beforeEach {
			hook()
		}
		// Deferred rather than registered with t.Cleanup, so that AfterEach
		// runs before the cleanups of the test, while its temporary
		// directory and context are still there. A scope whose BeforeEach
		// failed never gets here, so its AfterEach does not run. Deferred
		// calls run last in, first out: the innermost scope first, and each
		// scope in the order it was written.
		for _, hook := range slices.Backward(at.afterEach) {
			defer hook()
		}
	}
	if !c.throws {
		c.body.Call(in)

		return
	}
	panicked, value := catch(func() { c.body.Call(in) })
	if ok, want := matchThrown(panicked, value, c.thrown); !ok {
		fail(t, "expected the test "+want)
	}
}

// arguments fits one row of data to the parameters of the test.
func arguments(fn reflect.Type, args []any) (in []reflect.Value, problem string) {
	if args == nil && fn.NumIn() > 0 {
		return nil, fmt.Sprintf("the test takes arguments (%d); give them with With", fn.NumIn())
	}
	if fn.NumIn() != len(args) {
		return nil, fmt.Sprintf("the test takes %d arguments, but With gives %d", fn.NumIn(), len(args))
	}
	for i, arg := range args {
		v, ok := convert(reflect.ValueOf(arg), fn.In(i))
		if !ok {
			return nil, fmt.Sprintf("argument %d of the test is %s, but With gives %s (%T)", i+1, fn.In(i), format(arg), arg)
		}
		in = append(in, v)
	}

	return in, ""
}

// convert returns v as a value of type to. Besides assignable values, it
// accepts an untyped nil for types that have one, numbers that keep their
// value, and strings and booleans of another named type.
func convert(v reflect.Value, to reflect.Type) (reflect.Value, bool) {
	switch {
	case !v.IsValid():
		return reflect.Zero(to), nilable(to)
	case v.Type().AssignableTo(to):
		return v, true
	case number(v.Type()) && number(to):
		return convertNumber(v, to)
	case v.Kind() == to.Kind() && (v.Kind() == reflect.String || v.Kind() == reflect.Bool):
		return v.Convert(to), true
	}

	return v, false
}

// convertNumber converts a number to another kind of number when that keeps
// its value.
func convertNumber(v reflect.Value, to reflect.Type) (reflect.Value, bool) {
	// Up to here, every integer is a float64 of its own.
	const exact = 1 << 53
	toFloat := to.Kind() == reflect.Float32 || to.Kind() == reflect.Float64
	switch {
	case v.CanFloat() && toFloat:
		return v.Convert(to), true
	case v.CanFloat():
		if f := v.Float(); f != math.Trunc(f) || math.Abs(f) > exact {
			return v, false
		}
	case toFloat:
		if v.CanInt() && (v.Int() > exact || v.Int() < -exact) || v.CanUint() && v.Uint() > exact {
			return v, false
		}

		return v.Convert(to), true
	}
	c := v.Convert(to)

	return c, c.Convert(v.Type()).Equal(v) && negative(c) == negative(v)
}

// align returns want as a value of got's type when it differs only in the
// kind of number or in a named type, as constants do once they are held in an
// interface. Otherwise it returns want.
func align(got, want any) any {
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	if !g.IsValid() || !w.IsValid() || g.Type() == w.Type() || g.Kind() == reflect.Interface {
		return want
	}
	if c, ok := convert(w, g.Type()); ok && !w.Type().AssignableTo(g.Type()) {
		return c.Interface()
	}

	return want
}

func number(t reflect.Type) bool { return t.Kind() >= reflect.Int && t.Kind() <= reflect.Float64 }

func negative(v reflect.Value) bool {
	return v.CanInt() && v.Int() < 0 || v.CanFloat() && v.Float() < 0
}

func nilable(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Interface, reflect.Pointer, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan, reflect.UnsafePointer:
		return true
	}

	return false
}
