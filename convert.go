package earwig

import (
	"cmp"
	"math"
	"reflect"
	"time"
)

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
