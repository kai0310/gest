package gest

import (
	"reflect"
	"slices"
	"strings"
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
	groups []string
}

// todo is the reason a test that is still to be written is skipped with.
const todo = "TODO"

// Rows is a dataset. Each row holds the arguments of one run of the test.
type Rows [][]any

// Dataset is a dataset with named rows. Rows run in the order of their names.
type Dataset map[string][]any

type row struct {
	label string
	args  []any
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
func (c *Case) Todo() *Case { return c.Skip(todo) }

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

// Group puts the test, or the tests of this group, in the named groups. Run
// one group with gest --group=name or GEST_GROUP=name, and leave one out with
// gest --exclude-group=name or GEST_EXCLUDE_GROUP=name.
func (c *Case) Group(names ...string) *Case {
	c.groups = append(c.groups, names...)

	return c
}

func (c *Case) mustBeTest(name string) {
	if c.group != nil {
		panic(misused("%s cannot be used on Describe", name))
	}
}

// inherit returns the case with what the enclosing groups ask of it.
func (c *Case) inherit(outer Case) Case {
	n := *c
	n.only = n.only || outer.only
	n.parallel = n.parallel || outer.parallel
	n.groups = slices.Concat(outer.groups, n.groups)
	if outer.skipped {
		n.skipped, n.reason = true, outer.reason
	}

	return n
}
