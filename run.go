package earwig

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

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
