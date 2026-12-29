package gest

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// These environment variables choose which tests run. The gest command sets
// them for --filter, --exclude-filter, --group, --exclude-group and --todos,
// and they work with go test as well.
const (
	envFilter        = "GEST_FILTER"
	envExcludeFilter = "GEST_EXCLUDE_FILTER"
	envGroup         = "GEST_GROUP"
	envExcludeGroup  = "GEST_EXCLUDE_GROUP"
	envTodos         = "GEST_TODOS"
)

// notSelected is what a test function reports when the selection leaves it
// no tests. The gest command hides such a function.
const notSelected = "gest: no test here matches the selection"

// selection is the choice of tests made through the environment.
type selection struct {
	filter, exclude       *regexp.Regexp
	groups, excludeGroups []string
	todos                 bool
}

var selected = sync.OnceValue(func() selection {
	list := func(name string) []string {
		return slices.DeleteFunc(strings.Split(os.Getenv(name), ","), func(s string) bool { return s == "" })
	}

	return selection{
		filter:        pattern(os.Getenv(envFilter)),
		exclude:       pattern(os.Getenv(envExcludeFilter)),
		groups:        list(envGroup),
		excludeGroups: list(envExcludeGroup),
		todos:         os.Getenv(envTodos) != "",
	}
})

// pattern reads a filter as a regular expression that ignores case, as Pest
// does, or as plain text when it is not one.
func pattern(text string) *regexp.Regexp {
	if text == "" {
		return nil
	}
	re, err := regexp.Compile("(?i)" + text)
	if err != nil {
		re = regexp.MustCompile("(?i)" + regexp.QuoteMeta(text))
	}

	return re
}

func (s selection) active() bool {
	return s.filter != nil || s.exclude != nil || len(s.groups)+len(s.excludeGroups) > 0 || s.todos
}

// wants reports whether a test with this full name and these groups is
// chosen, apart from the filter on its name.
func (s selection) wants(c Case) bool {
	in := func(names []string) bool {
		return slices.ContainsFunc(names, func(name string) bool { return slices.Contains(c.groups, name) })
	}
	switch {
	case s.todos && (!c.skipped || c.reason != todo):
		return false
	case len(s.groups) > 0 && !in(s.groups):
		return false
	default:
		return !in(s.excludeGroups)
	}
}

func (s selection) named(name string) bool {
	return (s.filter == nil || s.filter.MatchString(name)) && (s.exclude == nil || !s.exclude.MatchString(name))
}

// narrow removes the tests that are not chosen, and the groups that are left
// empty. The name is the one of the enclosing scopes, as the gest command
// shows it: "TestCart › with two apples".
func (g *group) narrow(s selection, name string, outer Case) {
	g.cases = slices.DeleteFunc(g.cases, func(c *Case) bool {
		n := c.inherit(outer)
		full := name + " › " + n.name
		if n.group != nil {
			n.group.narrow(s, full, n)

			return len(n.group.cases) == 0
		}
		if !s.wants(n) {
			return true
		}
		if c.rows == nil {
			return !s.named(full)
		}
		c.rows = slices.DeleteFunc(c.rows, func(r row) bool { return !s.named(full + " with " + r.label) })

		return len(c.rows) == 0
	})
}
