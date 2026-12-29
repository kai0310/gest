package earwig

import (
	"cmp"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// Expectation checks one value. A check that does not hold fails the test and
// stops it at once.
type Expectation[T any] struct {
	// Not negates the next check, and only that one.
	Not *Expectation[T]

	t       testing.TB
	got     T
	negated bool
}

// Expect starts checking a value in the running test.
//
//	Expect(total).ToBe(300).Not.ToBe(0)
func Expect[T any](got T) *Expectation[T] { return expect(mustRun("Expect").t, got) }

func expect[T any](t testing.TB, got T) *Expectation[T] {
	e := &Expectation[T]{t: t, got: got}
	e.Not = &Expectation[T]{t: t, got: got, negated: true, Not: e}

	return e
}

// And goes on with another value.
//
// Its checks compare values held in an interface, so a number or a string of
// another type passes as long as the value is the same.
func (e *Expectation[T]) And(got any) *Expectation[any] { return expect(e.t, got) }

// Each checks every element of a slice or array, or every value of a map.
func (e *Expectation[T]) Each(check func(e *Expectation[any])) *Expectation[T] {
	e.t.Helper()
	v := e.value("Each", reflect.Slice, reflect.Array, reflect.Map)
	if e.negated {
		e.t.Fatal("Each cannot be used with Not; use Not inside it")
	}
	if v.Kind() == reflect.Map {
		for it := v.MapRange(); it.Next(); {
			check(expect(e.t, it.Value().Interface()))
		}

		return e
	}
	for i := range v.Len() {
		check(expect(e.t, v.Index(i).Interface()))
	}

	return e
}

// ToBe checks that the value is want, compared with ==.
func (e *Expectation[T]) ToBe(want T) *Expectation[T] {
	e.t.Helper()
	if v := reflect.ValueOf(&e.got).Elem(); !v.Comparable() || !reflect.ValueOf(&want).Elem().Comparable() {
		e.t.Fatalf("ToBe cannot compare %T with ==; use ToEqual", e.got)
	}

	return e.compare(any(e.got) == align(e.got, want), "to be", want)
}

// ToEqual checks that the value is deeply equal to want, as reflect.DeepEqual
// defines it: a nil slice is not an empty slice. Two time.Time values are
// equal when they are the same instant.
func (e *Expectation[T]) ToEqual(want T) *Expectation[T] {
	e.t.Helper()
	return e.compare(equal(e.got, want), "to equal", want)
}

// ToBeIn checks that the value is deeply equal to one of options.
func (e *Expectation[T]) ToBeIn(options []T) *Expectation[T] {
	e.t.Helper()
	ok := false
	for _, option := range options {
		ok = ok || equal(e.got, option)
	}

	return e.check(ok, "to be in "+format(options))
}

// ToBeTrue checks that the value is true.
func (e *Expectation[T]) ToBeTrue() *Expectation[T] {
	e.t.Helper()

	return e.check(e.value("ToBeTrue", reflect.Bool).Bool(), "to be true")
}

// ToBeFalse checks that the value is false.
func (e *Expectation[T]) ToBeFalse() *Expectation[T] {
	e.t.Helper()

	return e.check(!e.value("ToBeFalse", reflect.Bool).Bool(), "to be false")
}

// ToBeNil checks that the value is nil. An interface that holds a nil pointer,
// map, slice, func or channel counts as nil.
func (e *Expectation[T]) ToBeNil() *Expectation[T] {
	e.t.Helper()
	v := reflect.ValueOf(e.got)
	ok := !v.IsValid()
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		ok = v.IsNil()
	}

	return e.check(ok, "to be nil")
}

// ToBeZero checks that the value is the zero value of its type.
func (e *Expectation[T]) ToBeZero() *Expectation[T] {
	e.t.Helper()

	// The value held, not the interface that holds it: after And, T is any.
	v := reflect.ValueOf(e.got)

	return e.check(!v.IsValid() || v.IsZero(), "to be the zero value")
}

// ToBeEmpty checks that a string, slice, array, map or channel has no elements.
func (e *Expectation[T]) ToBeEmpty() *Expectation[T] {
	e.t.Helper()

	return e.check(e.value("ToBeEmpty", sized...).Len() == 0, "to be empty")
}

// ToHaveCount checks the number of elements of a slice, array, map or channel.
func (e *Expectation[T]) ToHaveCount(want int) *Expectation[T] {
	e.t.Helper()
	n := e.value("ToHaveCount", reflect.Slice, reflect.Array, reflect.Map, reflect.Chan).Len()

	return e.check(n == want, fmt.Sprintf("to have count %d (it has %d)", want, n))
}

// ToHaveLength checks the number of characters of a string, or the number of
// elements of a slice, array, map or channel.
func (e *Expectation[T]) ToHaveLength(want int) *Expectation[T] {
	e.t.Helper()
	v := e.value("ToHaveLength", sized...)
	n := v.Len()
	if v.Kind() == reflect.String {
		n = utf8.RuneCountInString(v.String())
	}

	return e.check(n == want, fmt.Sprintf("to have length %d (it has %d)", want, n))
}

// ToContain checks that a string contains every one of wants as a substring,
// or that a slice, an array or the values of a map contain every one of them.
// With Not, it checks that none of them is contained.
func (e *Expectation[T]) ToContain(wants ...any) *Expectation[T] {
	e.t.Helper()
	v := e.value("ToContain", reflect.String, reflect.Slice, reflect.Array, reflect.Map)
	if len(wants) == 0 {
		e.t.Fatal("ToContain needs at least one value")
	}
	for _, want := range wants {
		found := false
		switch v.Kind() {
		case reflect.String:
			text := reflect.ValueOf(want)
			if text.Kind() != reflect.String {
				e.t.Fatalf("ToContain on a string needs strings, not %T", want)
			}
			found = strings.Contains(v.String(), text.String())
		case reflect.Map:
			e.mustFit("ToContain", want, v.Type().Elem())
			for it := v.MapRange(); it.Next(); {
				found = found || same(it.Value(), want)
			}
		default:
			e.mustFit("ToContain", want, v.Type().Elem())
			for i := range v.Len() {
				found = found || same(v.Index(i), want)
			}
		}
		e.check(found, "to contain "+format(want))
	}

	return e.positive()
}

// ToHaveKey checks that a map has the key.
func (e *Expectation[T]) ToHaveKey(key any) *Expectation[T] {
	e.t.Helper()
	v := e.value("ToHaveKey", reflect.Map)
	k := reflect.New(v.Type().Key()).Elem()
	k.Set(e.mustFit("ToHaveKey", key, v.Type().Key()))
	if !k.Comparable() {
		e.t.Fatalf("ToHaveKey cannot use %T as a key", key)
	}

	return e.check(v.MapIndex(k).IsValid(), "to have key "+format(key))
}

// ToHaveKeys checks that a map has every one of keys. With Not, it checks
// that it has none of them.
func (e *Expectation[T]) ToHaveKeys(keys ...any) *Expectation[T] {
	e.t.Helper()
	if len(keys) == 0 {
		e.t.Fatal("ToHaveKeys needs at least one key")
	}
	for _, key := range keys {
		e.ToHaveKey(key)
	}

	return e.positive()
}

// ToHaveProperty checks that a struct, or a pointer to one, has an exported
// field called name. Given a value, it also checks that the field is deeply
// equal to it.
func (e *Expectation[T]) ToHaveProperty(name string, want ...any) *Expectation[T] {
	e.t.Helper()
	v := e.value("ToHaveProperty", reflect.Struct, reflect.Pointer)
	for v.Kind() == reflect.Pointer && !v.IsNil() {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct || len(want) > 1 {
		e.t.Fatalf("ToHaveProperty needs a struct, a field name and at most one value, not %T", e.got)
	}
	field, found := v.Type().FieldByName(name)
	found = found && field.IsExported()
	if len(want) == 0 {
		return e.check(found, "to have property "+name)
	}
	if !found {
		e.t.Fatalf("%T has no property %s", e.got, name)
	}
	e.mustFit("ToHaveProperty", want[0], field.Type)
	got, err := v.FieldByIndexErr(field.Index)
	if err != nil {
		e.t.Fatalf("ToHaveProperty: %v", err)
	}

	return e.check(same(got, want[0]), "to have property "+name+" "+format(want[0]))
}

// ToStartWith checks that a string starts with prefix.
func (e *Expectation[T]) ToStartWith(prefix string) *Expectation[T] {
	e.t.Helper()

	return e.check(strings.HasPrefix(e.value("ToStartWith", reflect.String).String(), prefix), "to start with "+format(prefix))
}

// ToEndWith checks that a string ends with suffix.
func (e *Expectation[T]) ToEndWith(suffix string) *Expectation[T] {
	e.t.Helper()

	return e.check(strings.HasSuffix(e.value("ToEndWith", reflect.String).String(), suffix), "to end with "+format(suffix))
}

// ToMatch checks that a string matches the regular expression.
func (e *Expectation[T]) ToMatch(pattern string) *Expectation[T] {
	e.t.Helper()
	text := e.value("ToMatch", reflect.String).String()
	re, err := regexp.Compile(pattern)
	if err != nil {
		e.t.Fatalf("ToMatch: %v", err)
	}

	return e.check(re.MatchString(text), "to match /"+pattern+"/")
}

// ToBeGreaterThan checks that a number, a string or a time.Time is greater
// than want.
func (e *Expectation[T]) ToBeGreaterThan(want T) *Expectation[T] {
	e.t.Helper()
	order, ordered := e.order("ToBeGreaterThan", want)

	return e.check(ordered && order > 0, "to be greater than "+format(want))
}

// ToBeGreaterThanOrEqual checks that the value is want or greater.
func (e *Expectation[T]) ToBeGreaterThanOrEqual(want T) *Expectation[T] {
	e.t.Helper()
	order, ordered := e.order("ToBeGreaterThanOrEqual", want)

	return e.check(ordered && order >= 0, "to be greater than or equal to "+format(want))
}

// ToBeLessThan checks that the value is less than want.
func (e *Expectation[T]) ToBeLessThan(want T) *Expectation[T] {
	e.t.Helper()
	order, ordered := e.order("ToBeLessThan", want)

	return e.check(ordered && order < 0, "to be less than "+format(want))
}

// ToBeLessThanOrEqual checks that the value is want or less.
func (e *Expectation[T]) ToBeLessThanOrEqual(want T) *Expectation[T] {
	e.t.Helper()
	order, ordered := e.order("ToBeLessThanOrEqual", want)

	return e.check(ordered && order <= 0, "to be less than or equal to "+format(want))
}

// ToBeBetween checks that the value is from low to high, both included.
func (e *Expectation[T]) ToBeBetween(low, high T) *Expectation[T] {
	e.t.Helper()
	fromLow, a := e.order("ToBeBetween", low)
	fromHigh, b := e.order("ToBeBetween", high)

	return e.check(a && b && fromLow >= 0 && fromHigh <= 0, "to be between "+format(low)+" and "+format(high))
}

// ToMatchError checks that the value is an error that errors.Is matches with
// target.
func (e *Expectation[T]) ToMatchError(target error) *Expectation[T] {
	e.t.Helper()
	err, isError := any(e.got).(error)
	if !isError && any(e.got) != nil {
		e.t.Fatalf("ToMatchError cannot be used with %T", e.got)
	}

	return e.check(errors.Is(err, target), "to match error "+format(target))
}

// ToThrow checks that a func without parameters panics.
//
// Each of wants narrows the panic down: a string must be part of its message,
// and an error must match its value with errors.Is.
func (e *Expectation[T]) ToThrow(wants ...any) *Expectation[T] {
	e.t.Helper()
	fn := reflect.ValueOf(e.got)
	if fn.Kind() != reflect.Func || fn.IsNil() || fn.Type().NumIn() > 0 {
		e.t.Fatalf("ToThrow needs a non-nil func without parameters, not %T", e.got)
	}
	if problem := checkThrown(wants); problem != "" {
		e.t.Fatal(problem)
	}
	panicked, value := catch(func() { fn.Call(nil) })

	return e.check(matchThrown(panicked, value, wants))
}

func checkThrown(wants []any) string {
	for _, want := range wants {
		switch want.(type) {
		case string, error:
		default:
			return fmt.Sprintf("a panic is matched with a string or an error, not %T", want)
		}
	}

	return ""
}

func matchThrown(panicked bool, value any, wants []any) (ok bool, want string) {
	ok, want = panicked, "to throw"
	for i, w := range wants {
		if i > 0 {
			want += " and"
		}
		want += " " + format(w)
		if target, isError := w.(error); isError {
			err, _ := value.(error)
			ok = ok && errors.Is(err, target)
		} else {
			ok = ok && strings.Contains(fmt.Sprint(value), w.(string))
		}
	}
	if panicked {
		want += fmt.Sprintf(" (it threw: %v)", value)
	}

	return ok, want
}

// ToSatisfy checks the value with a function of your own. The description is
// shown when the check fails.
func (e *Expectation[T]) ToSatisfy(description string, ok func(got T) bool) *Expectation[T] {
	e.t.Helper()

	return e.check(ok(e.got), "to satisfy: "+description)
}

var sized = []reflect.Kind{reflect.String, reflect.Slice, reflect.Array, reflect.Map, reflect.Chan}

// same reports whether an element or a field is deeply equal to want. An
// untyped nil is equal to a nil pointer, map, slice and so on.
func same(v reflect.Value, want any) bool {
	if want == nil {
		return v.IsZero()
	}

	return equal(v.Interface(), want)
}

// equal reports whether two values are deeply equal. A number or a string of
// another type is equal when its value is, and so are two times that are the
// same instant.
func equal(got, want any) bool {
	want = align(got, want)
	if g, isTime := got.(time.Time); isTime {
		if w, isTime := want.(time.Time); isTime {
			return g.Equal(w)
		}
	}

	return reflect.DeepEqual(got, want)
}

func catch(fn func()) (panicked bool, value any) {
	// runtime.Goexit, which t.FailNow calls, leaves value nil and is not a panic.
	defer func() {
		if value = recover(); value != nil {
			panicked = true
		}
	}()
	fn()

	return false, nil
}

func (e *Expectation[T]) positive() *Expectation[T] {
	if e.negated {
		return e.Not
	}

	return e
}

func (e *Expectation[T]) check(ok bool, want string) *Expectation[T] {
	e.t.Helper()
	if ok == e.negated {
		e.t.Fatalf("expected %s\n%s%s", format(e.got), e.negation(), want)
	}

	return e.positive()
}

// compare is check for two values. When they span several lines, it shows
// their difference line by line.
func (e *Expectation[T]) compare(ok bool, verb string, want T) *Expectation[T] {
	e.t.Helper()
	if ok == e.negated {
		got, w := format(e.got), format(want)
		switch {
		case e.negated:
		case got == w && strings.Contains(got, "\n"):
			e.t.Fatalf("expected the value %s one that looks the same but is not equal; a pointer or the type of a value inside it differs\n%s", verb, got)
		case got == w:
			got, w = fmt.Sprintf("%s (%T)", got, e.got), fmt.Sprintf("%s (%T), which looks the same but is not equal", w, want)
		case strings.Contains(got+w, "\n"):
			e.t.Fatalf("expected the value %s the wanted one (- want, + got)\n%s", verb, diff(w, got))
		}
		e.t.Fatalf("expected %s\n%s%s %s", got, e.negation(), verb, w)
	}

	return e.positive()
}

func (e *Expectation[T]) negation() string {
	if e.negated {
		return "not "
	}

	return ""
}

// value returns the value when it is one of kinds. Anything else is a mistake
// in the test, so it fails even with Not.
func (e *Expectation[T]) value(method string, kinds ...reflect.Kind) reflect.Value {
	e.t.Helper()
	v := reflect.ValueOf(e.got)
	for _, kind := range kinds {
		if v.Kind() == kind {
			return v
		}
	}
	e.t.Fatalf("%s cannot be used with %T", method, e.got)

	return v
}

// mustFit returns value as a value of type into. A value that can never be
// found because of its type is a mistake in the test, so it fails.
func (e *Expectation[T]) mustFit(method string, value any, into reflect.Type) reflect.Value {
	e.t.Helper()
	v, ok := convert(reflect.ValueOf(value), into)
	if !ok {
		e.t.Fatalf("%s needs %s, not %T", method, into, value)
	}

	return v
}

// order compares the value with want. ordered is false when they have no
// order, as with NaN.
func (e *Expectation[T]) order(method string, want T) (order int, ordered bool) {
	e.t.Helper()
	if got, isTime := any(e.got).(time.Time); isTime {
		if w, same := any(want).(time.Time); same {
			return got.Compare(w), true
		}
	}
	a, b := reflect.ValueOf(e.got), reflect.ValueOf(align(e.got, want))
	switch {
	case !a.IsValid() || !b.IsValid():
	case number(a.Type()) && number(b.Type()):
		return compareNumbers(a, b)
	case a.Kind() == reflect.String && b.Kind() == reflect.String:
		return cmp.Compare(a.String(), b.String()), true
	}
	e.t.Fatalf("%s cannot compare %T with %T", method, e.got, want)

	return 0, false
}

// compareNumbers compares two numbers of any kind by their value.
func compareNumbers(a, b reflect.Value) (order int, ordered bool) {
	float := func(v reflect.Value) float64 {
		switch {
		case v.CanInt():
			return float64(v.Int())
		case v.CanUint():
			return float64(v.Uint())
		}

		return v.Float()
	}
	switch {
	case a.CanFloat() || b.CanFloat():
		x, y := float(a), float(b)

		return cmp.Compare(x, y), x == x && y == y
	case a.CanInt() && b.CanInt():
		return cmp.Compare(a.Int(), b.Int()), true
	case a.CanUint() && b.CanUint():
		return cmp.Compare(a.Uint(), b.Uint()), true
	case a.CanInt():
		if a.Int() < 0 {
			return -1, true
		}

		return cmp.Compare(uint64(a.Int()), b.Uint()), true
	default:
		if b.Int() < 0 {
			return 1, true
		}

		return cmp.Compare(a.Uint(), uint64(b.Int())), true
	}
}
