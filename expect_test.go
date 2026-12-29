package gest

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

var itoa = strconv.Itoa

// recorder is a testing.TB that only records the failure.
type recorder struct {
	testing.TB
	message string
}

func (r *recorder) Helper() {}

func (r *recorder) Fatal(args ...any) {
	r.message = fmt.Sprint(args...)
	runtime.Goexit()
}

func (r *recorder) Fatalf(format string, args ...any) { r.Fatal(fmt.Sprintf(format, args...)) }

// failure returns the message of the failure of check, or "" when it passes.
func failure(check func(t testing.TB)) string {
	r := &recorder{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		check(r)
	}()
	<-done

	return r.message
}

type point struct{ X, Y int }

func TestExpectations(t *testing.T) {
	now := time.Now()
	var nilPointer *point
	var nilError error
	wrapped := fmt.Errorf("open: %w", fs.ErrNotExist)

	// pass holds and fail does not. With Not, it is the other way round.
	for name, c := range map[string]struct{ pass, fail func(t testing.TB, not bool) }{
		"ToBe":                      {on(1, func(e *exp[int]) { e.ToBe(1) }), on(1, func(e *exp[int]) { e.ToBe(2) })},
		"ToBe struct":               {on(point{1, 2}, func(e *exp[point]) { e.ToBe(point{1, 2}) }), on(point{1, 2}, func(e *exp[point]) { e.ToBe(point{}) })},
		"ToBe pointer":              {on(nilPointer, func(e *exp[*point]) { e.ToBe(nil) }), on(&point{}, func(e *exp[*point]) { e.ToBe(&point{}) })},
		"ToBe nil error":            {on(nilError, func(e *exp[error]) { e.ToBe(nil) }), on(wrapped, func(e *exp[error]) { e.ToBe(nil) })},
		"ToEqual":                   {on([]int{1}, func(e *exp[[]int]) { e.ToEqual([]int{1}) }), on([]int{1}, func(e *exp[[]int]) { e.ToEqual([]int{2}) })},
		"ToEqual time":              {on(now, func(e *exp[time.Time]) { e.ToEqual(now.UTC().Round(0)) }), on(now, func(e *exp[time.Time]) { e.ToEqual(now.Add(1)) })},
		"ToBeIn":                    {on(2, func(e *exp[int]) { e.ToBeIn([]int{1, 2}) }), on(3, func(e *exp[int]) { e.ToBeIn([]int{1, 2}) })},
		"ToBeTrue":                  {on(true, func(e *exp[bool]) { e.ToBeTrue() }), on(false, func(e *exp[bool]) { e.ToBeTrue() })},
		"ToBeFalse":                 {on(false, func(e *exp[bool]) { e.ToBeFalse() }), on(true, func(e *exp[bool]) { e.ToBeFalse() })},
		"ToBeNil":                   {on(nilPointer, func(e *exp[*point]) { e.ToBeNil() }), on(&point{}, func(e *exp[*point]) { e.ToBeNil() })},
		"ToBeNil any":               {on(any(nilPointer), func(e *exp[any]) { e.ToBeNil() }), on(any(0), func(e *exp[any]) { e.ToBeNil() })},
		"ToBeZero":                  {on(point{}, func(e *exp[point]) { e.ToBeZero() }), on(point{X: 1}, func(e *exp[point]) { e.ToBeZero() })},
		"ToBeEmpty":                 {on("", func(e *exp[string]) { e.ToBeEmpty() }), on("a", func(e *exp[string]) { e.ToBeEmpty() })},
		"ToHaveCount":               {on([]int{1, 2}, func(e *exp[[]int]) { e.ToHaveCount(2) }), on([]int{1, 2}, func(e *exp[[]int]) { e.ToHaveCount(3) })},
		"ToContain text":            {on("hello", func(e *exp[string]) { e.ToContain("he", "lo") }), on("hello", func(e *exp[string]) { e.ToContain("x", "y") })},
		"ToContain slice":           {on([]int{1, 2}, func(e *exp[[]int]) { e.ToContain(2) }), on([]int{1, 2}, func(e *exp[[]int]) { e.ToContain(3) })},
		"ToHaveKey":                 {on(map[string]int{"a": 0}, func(e *exp[map[string]int]) { e.ToHaveKey("a") }), on(map[string]int{}, func(e *exp[map[string]int]) { e.ToHaveKey("a") })},
		"ToStartWith":               {on("hello", func(e *exp[string]) { e.ToStartWith("he") }), on("hello", func(e *exp[string]) { e.ToStartWith("lo") })},
		"ToEndWith":                 {on("hello", func(e *exp[string]) { e.ToEndWith("lo") }), on("hello", func(e *exp[string]) { e.ToEndWith("he") })},
		"ToMatch":                   {on("a1", func(e *exp[string]) { e.ToMatch(`^a\d$`) }), on("ab", func(e *exp[string]) { e.ToMatch(`^a\d$`) })},
		"ToBeGreaterThan":           {on(2, func(e *exp[int]) { e.ToBeGreaterThan(1) }), on(1, func(e *exp[int]) { e.ToBeGreaterThan(1) })},
		"ToBeGreaterThanOrEqual":    {on(uint8(1), func(e *exp[uint8]) { e.ToBeGreaterThanOrEqual(1) }), on(uint8(0), func(e *exp[uint8]) { e.ToBeGreaterThanOrEqual(1) })},
		"ToBeLessThan":              {on("a", func(e *exp[string]) { e.ToBeLessThan("b") }), on("b", func(e *exp[string]) { e.ToBeLessThan("b") })},
		"ToBeLessThanOrEqual":       {on(now, func(e *exp[time.Time]) { e.ToBeLessThanOrEqual(now) }), on(now, func(e *exp[time.Time]) { e.ToBeLessThanOrEqual(now.Add(-1)) })},
		"ToBeLessThanOrEqual NaN":   {on(1.0, func(e *exp[float64]) { e.ToBeLessThanOrEqual(1) }), on(math.NaN(), func(e *exp[float64]) { e.ToBeLessThanOrEqual(1) })},
		"ToMatchError":              {on(wrapped, func(e *exp[error]) { e.ToMatchError(fs.ErrNotExist) }), on(nilError, func(e *exp[error]) { e.ToMatchError(fs.ErrNotExist) })},
		"ToThrow":                   {on(func() { panic("boom") }, func(e *exp[func()]) { e.ToThrow() }), on(func() {}, func(e *exp[func()]) { e.ToThrow() })},
		"ToThrow with":              {on(func() { panic(errors.New("boom!")) }, func(e *exp[func()]) { e.ToThrow("boom") }), on(func() { panic("boom") }, func(e *exp[func()]) { e.ToThrow("bang") })},
		"ToThrow error":             {on(func() { panic(wrapped) }, func(e *exp[func()]) { e.ToThrow(fs.ErrNotExist) }), on(func() { panic("boom") }, func(e *exp[func()]) { e.ToThrow(fs.ErrNotExist) })},
		"ToHaveLength":              {on("日本語", func(e *exp[string]) { e.ToHaveLength(3) }), on("日本語", func(e *exp[string]) { e.ToHaveLength(9) })},
		"ToHaveKeys":                {on(map[string]int{"a": 0, "b": 0}, func(e *exp[map[string]int]) { e.ToHaveKeys("a", "b") }), on(map[string]int{}, func(e *exp[map[string]int]) { e.ToHaveKeys("a", "b") })},
		"ToHaveProperty":            {on(&point{X: 1}, func(e *exp[*point]) { e.ToHaveProperty("X") }), on(point{}, func(e *exp[point]) { e.ToHaveProperty("Z") })},
		"ToHaveProperty value":      {on(&point{X: 1}, func(e *exp[*point]) { e.ToHaveProperty("X", 1) }), on(point{}, func(e *exp[point]) { e.ToHaveProperty("X", 1) })},
		"ToHaveProperty nil":        {on(loop{}, func(e *exp[loop]) { e.ToHaveProperty("Next", nil) }), on(loop{Next: &loop{}}, func(e *exp[loop]) { e.ToHaveProperty("Next", nil) })},
		"ToBeBetween":               {on(1, func(e *exp[int]) { e.ToBeBetween(1, 2) }), on(3, func(e *exp[int]) { e.ToBeBetween(1, 2) })},
		"ToContain map":             {on(map[string]int{"a": 1}, func(e *exp[map[string]int]) { e.ToContain(1) }), on(map[string]int{"a": 1}, func(e *exp[map[string]int]) { e.ToContain(2) })},
		"ToContain number":          {on([]int64{1, 2}, func(e *exp[[]int64]) { e.ToContain(2) }), on([]float64{1.5}, func(e *exp[[]float64]) { e.ToContain(1) })},
		"ToHaveKey number":          {on(map[int64]bool{1: true}, func(e *exp[map[int64]bool]) { e.ToHaveKey(1) }), on(map[int64]bool{1: true}, func(e *exp[map[int64]bool]) { e.ToHaveKey(2) })},
		"ToHaveProperty number":     {on(struct{ N int64 }{3}, func(e *exp[struct{ N int64 }]) { e.ToHaveProperty("N", 3) }), on(struct{ N int64 }{3}, func(e *exp[struct{ N int64 }]) { e.ToHaveProperty("N", 4) })},
		"ToThrow named func":        {on(thrower(func() { panic("boom") }), func(e *exp[thrower]) { e.ToThrow("boom") }), on(thrower(func() {}), func(e *exp[thrower]) { e.ToThrow() })},
		"any ToBe":                  {on(any(int64(3)), func(e *exp[any]) { e.ToBe(3) }), on(any(int64(3)), func(e *exp[any]) { e.ToBe(4) })},
		"any ToBe float":            {on(any(3.0), func(e *exp[any]) { e.ToBe(3) }), on(any(3.5), func(e *exp[any]) { e.ToBe(3) })},
		"any ToBe named":            {on(any(status("a")), func(e *exp[any]) { e.ToBe("a") }), on(any(status("a")), func(e *exp[any]) { e.ToBe("b") })},
		"any ToEqual":               {on(any(uint8(3)), func(e *exp[any]) { e.ToEqual(3) }), on(any(uint8(3)), func(e *exp[any]) { e.ToEqual(-3) })},
		"any ToBeIn":                {on(any(int32(2)), func(e *exp[any]) { e.ToBeIn([]any{1, 2}) }), on(any(int32(3)), func(e *exp[any]) { e.ToBeIn([]any{1, 2}) })},
		"any ToBeGreaterThan":       {on(any(int64(2)), func(e *exp[any]) { e.ToBeGreaterThan(1) }), on(any(uint(1)), func(e *exp[any]) { e.ToBeGreaterThan(1) })},
		"any ToBeBetween":           {on(any(1.5), func(e *exp[any]) { e.ToBeBetween(1, 2) }), on(any(2.5), func(e *exp[any]) { e.ToBeBetween(1, 2) })},
		"any ToBeZero":              {on(any(0), func(e *exp[any]) { e.ToBeZero() }), on(any(1), func(e *exp[any]) { e.ToBeZero() })},
		"any ToBeZero nil":          {on(any(nil), func(e *exp[any]) { e.ToBeZero() }), on(any("a"), func(e *exp[any]) { e.ToBeZero() })},
		"any ToBeGreaterThan float": {on(any(5), func(e *exp[any]) { e.ToBeGreaterThan(4.5) }), on(any(4), func(e *exp[any]) { e.ToBeGreaterThan(4.5) })},
		"any ToBeGreaterThan signs": {on(any(uint(5)), func(e *exp[any]) { e.ToBeGreaterThan(-1) }), on(any(-1), func(e *exp[any]) { e.ToBeGreaterThan(uint(5)) })},
		"any ToBe large":            {on(any(int64(1<<53)), func(e *exp[any]) { e.ToBe(float64(1 << 53)) }), on(any(int64(math.MaxInt64)), func(e *exp[any]) { e.ToBe(float64(1 << 63)) })},
		"time ToBeIn":               {on(now, func(e *exp[time.Time]) { e.ToBeIn([]time.Time{now.UTC()}) }), on(now, func(e *exp[time.Time]) { e.ToBeIn([]time.Time{now.Add(1)}) })},
		"time ToContain":            {on([]time.Time{now}, func(e *exp[[]time.Time]) { e.ToContain(now.UTC()) }), on([]time.Time{now}, func(e *exp[[]time.Time]) { e.ToContain(now.Add(1)) })},
		"time ToHaveProperty":       {on(stamped{now}, func(e *exp[stamped]) { e.ToHaveProperty("At", now.UTC()) }), on(stamped{now}, func(e *exp[stamped]) { e.ToHaveProperty("At", now.Add(1)) })},
		"ToSatisfy":                 {on(2, func(e *exp[int]) { e.ToSatisfy("even", even) }), on(1, func(e *exp[int]) { e.ToSatisfy("even", even) })},
	} {
		t.Run(name, func(t *testing.T) {
			for _, not := range []bool{false, true} {
				if got := failure(func(t testing.TB) { c.pass(t, not) }); (got != "") != not {
					t.Errorf("pass with not=%v: %q", not, got)
				}
				if got := failure(func(t testing.TB) { c.fail(t, not) }); (got != "") == not {
					t.Errorf("fail with not=%v: %q", not, got)
				}
			}
		})
	}
}

type exp[T any] = Expectation[T]

func even(n int) bool { return n%2 == 0 }

func on[T any](got T, check func(e *exp[T])) func(testing.TB, bool) {
	return func(t testing.TB, not bool) {
		e := expect(t, got)
		if not {
			e = e.Not
		}
		check(e)
	}
}

// A mistake in the test fails with Not too.
func TestMisuseAlwaysFails(t *testing.T) {
	for want, check := range map[string]func(t testing.TB, not bool){
		"ToBe cannot compare []int":                        on([]int{1}, func(e *exp[[]int]) { e.ToBe([]int{1}) }),
		"ToBeTrue cannot be used with int":                 on(1, func(e *exp[int]) { e.ToBeTrue() }),
		"ToHaveCount cannot be used with int":              on(1, func(e *exp[int]) { e.ToHaveCount(1) }),
		"ToContain needs int, not string":                  on([]int{1}, func(e *exp[[]int]) { e.ToContain("1") }),
		"ToContain on a string needs strings":              on("1", func(e *exp[string]) { e.ToContain(1) }),
		"ToContain needs at least one value":               on("1", func(e *exp[string]) { e.ToContain() }),
		"ToHaveKey needs string, not int":                  on(map[string]int{}, func(e *exp[map[string]int]) { e.ToHaveKey(1) }),
		"ToMatch: error parsing regexp":                    on("a", func(e *exp[string]) { e.ToMatch("(") }),
		"ToBeGreaterThanOrEqual cannot compare gest.point": on(point{}, func(e *exp[point]) { e.ToBeGreaterThanOrEqual(point{}) }),
		"ToMatchError cannot be used with int":             on(1, func(e *exp[int]) { e.ToMatchError(fs.ErrExist) }),
		"ToHaveProperty needs int, not string":             on(point{}, func(e *exp[point]) { e.ToHaveProperty("X", "1") }),
		"a panic is matched with a string":                 on(func() {}, func(e *exp[func()]) { e.ToThrow(1) }),
		"ToHaveKey cannot use []int as a key":              on(map[any]int{1: 1}, func(e *exp[map[any]int]) { e.ToHaveKey([]int{1}) }),
		"ToThrow needs a non-nil func without parameters":  on(1, func(e *exp[int]) { e.ToThrow() }),
	} {
		for _, not := range []bool{false, true} {
			if got := failure(func(t testing.TB) { check(t, not) }); !strings.HasPrefix(got, want) {
				t.Errorf("not=%v: got %q, want %q", not, got, want)
			}
		}
	}
}

func TestNotAppliesOnlyToTheNextCheck(t *testing.T) {
	expect(t, 5).Not.ToBe(4).ToBe(5).Not.ToBe(4).ToBe(5)
}

type stamped struct{ At time.Time }

type thrower func()

type status string

type brokenStringer struct{ p *int }

func (b brokenStringer) String() string { return itoa(*b.p) }

type loop struct{ Next *loop }

func TestMessages(t *testing.T) {
	cycle := &loop{}
	cycle.Next = cycle
	for want, check := range map[string]func(t testing.TB){
		"expected 1\nto be 2":             func(t testing.TB) { expect(t, 1).ToBe(2) },
		"expected \"a\"\nnot to be \"a\"": func(t testing.TB) { expect(t, "a").Not.ToBe("a") },
		"(- want, + got)\n  a\n- b\n+ c\n  d": func(t testing.TB) {
			expect(t, "a\nc\nd").ToEqual("a\nb\nd")
		},
		"looks the same but is not equal": func(t testing.TB) { expect(t, &point{}).ToBe(&point{}) },
		"[]int(nil)":                      func(t testing.TB) { expect(t, []int{}).ToEqual(nil) },
		"PANIC":                           func(t testing.TB) { expect(t, brokenStringer{}).Not.ToBeZero() },
		"...":                             func(t testing.TB) { expect(t, cycle).ToBeNil() },
		`[]uint8("hi")`:                   func(t testing.TB) { expect(t, []byte("hi")).ToBeEmpty() },
		"expected func()\nnot to throw":   func(t testing.TB) { expect(t, func() { panic("x") }).Not.ToThrow() },
		"ToBeGreaterThan cannot compare int64 with string": func(t testing.TB) { expect(t, any(int64(1))).ToBeGreaterThan("a") },
		"looks the same but is not equal; a pointer or the type": func(t testing.TB) {
			long := strings.Repeat("a", 70)
			expect(t, []any{long, 1}).ToEqual([]any{long, int64(1)})
		},
		"it has 2":       func(t testing.TB) { expect(t, []int{1, 2}).ToHaveCount(1) },
		"it threw: boom": func(t testing.TB) { expect(t, func() { panic("boom") }).ToThrow("bang") },
	} {
		if got := failure(check); !strings.Contains(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestEachAndAnd(t *testing.T) {
	seen := 0
	expect(t, []int{1, 2}).Each(func(e *Expectation[any]) {
		seen++
		e.ToBeGreaterThan(0).Not.ToBe(3)
	}).And("a").ToBe("a")
	expect(t, map[string]int{"a": 1}).Each(func(e *Expectation[any]) { e.ToBe(1) })
	expect(t, seen).ToBe(2)
	if got := failure(func(t testing.TB) {
		expect(t, []int{1, 0}).Each(func(e *Expectation[any]) { e.ToBeGreaterThan(0) })
	}); !strings.HasPrefix(got, "expected 0\n") {
		t.Errorf("%q", got)
	}
}

func TestNarrow(t *testing.T) {
	suite := func() *group {
		leaf := func(name string, groups ...string) *Case { return &Case{name: name, groups: groups} }
		inner := &group{cases: []*Case{leaf("it charges the card", "slow"), leaf("it sends a receipt")}}

		return &group{cases: []*Case{
			leaf("it starts empty"),
			{name: "checkout", group: inner, groups: []string{"payments"}},
			{name: "it rounds", rows: []row{{label: "up"}, {label: "down"}}},
			{name: "applies a coupon", skipped: true, reason: todo},
		}}
	}
	names := func(g *group) []string {
		var out []string
		var walk func(g *group, prefix string)
		walk = func(g *group, prefix string) {
			for _, c := range g.cases {
				switch {
				case c.group != nil:
					walk(c.group, prefix+c.name+" › ")
				case c.rows != nil:
					for _, r := range c.rows {
						out = append(out, prefix+c.name+" with "+r.label)
					}
				default:
					out = append(out, prefix+c.name)
				}
			}
		}
		walk(g, "")

		return out
	}
	for name, c := range map[string]struct {
		s    selection
		want []string
	}{
		"a filter":             {selection{filter: pattern("receipt")}, []string{"checkout › it sends a receipt"}},
		"a filter on the path": {selection{filter: pattern("^TestCart › it starts")}, []string{"it starts empty"}},
		"a filter on a row":    {selection{filter: pattern("rounds with up")}, []string{"it rounds with up"}},
		"an excluded name":     {selection{exclude: pattern("checkout|rounds|coupon")}, []string{"it starts empty"}},
		"a group":              {selection{groups: []string{"slow"}}, []string{"checkout › it charges the card"}},
		"an inherited group":   {selection{groups: []string{"payments"}, excludeGroups: []string{"slow"}}, []string{"checkout › it sends a receipt"}},
		"the todos":            {selection{todos: true}, []string{"applies a coupon"}},
		"not a pattern":        {selection{filter: pattern("(")}, nil},
		"nothing":              {selection{filter: pattern("no such test")}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			g := suite()
			g.narrow(c.s, "TestCart", Case{})
			if got := names(g); !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
			if !c.s.active() {
				t.Error("the selection must be active")
			}
		})
	}
	if (selection{}).active() || pattern("") != nil {
		t.Error("no selection must not be active")
	}
}

func TestConvert(t *testing.T) {
	for _, c := range []struct {
		value any
		to    any
		ok    bool
	}{
		{1, int64(0), true},
		{3.0, 0, true},
		{3.5, 0, false},
		{300, uint8(0), false},
		{-1, uint(0), false},
		{uint64(math.MaxUint64), int64(0), false},
		{math.NaN(), 0, false},
		{math.NaN(), float32(0), true},
		{math.Inf(1), 0, false},
		{int64(math.MaxInt64), 0.0, false},
		{int64(1 << 53), 0.0, true},
		{float64(1 << 60), int64(0), false},
		{"a", status(""), true},
		{"a", 0, false},
		{nil, (*point)(nil), true},
		{nil, 0, false},
	} {
		got, ok := convert(reflect.ValueOf(c.value), reflect.TypeOf(c.to))
		if ok != c.ok || ok && got.Type() != reflect.TypeOf(c.to) {
			t.Errorf("convert(%v, %T) = %v, %v", c.value, c.to, got, ok)
		}
	}
}
