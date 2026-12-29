package earwig

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	maxDepth = 8
	maxCells = 1_000_000
)

// format returns the text that shows a value in a failure. Short values take
// one line; nested ones take a line per item.
func format(v any) string {
	return formatValue(reflect.ValueOf(v), 0)
}

func formatValue(v reflect.Value, depth int) string {
	if !v.IsValid() {
		return "nil"
	}
	if depth > maxDepth {
		return "..."
	}
	if v.CanInterface() && (v.Kind() != reflect.Pointer || !v.IsNil()) {
		// Left to fmt rather than calling x.Error() or x.String(), because fmt
		// carries on when they panic.
		switch x := v.Interface().(type) {
		case error:
			return fmt.Sprintf("%T(%q)", x, x)
		case fmt.Stringer:
			return fmt.Sprintf("%T(%s)", x, x)
		}
	}
	switch v.Kind() {
	case reflect.String:
		if s := v.String(); strings.Contains(s, "\n") {
			return s
		}

		return strconv.Quote(v.String())
	case reflect.Interface:
		return formatValue(v.Elem(), depth)
	case reflect.Pointer:
		if v.IsNil() {
			return "nil"
		}

		return "&" + formatValue(v.Elem(), depth+1)
	case reflect.Struct:
		parts := make([]string, v.NumField())
		for i := range parts {
			parts[i] = v.Type().Field(i).Name + ": " + formatValue(v.Field(i), depth+1)
		}

		return v.Type().String() + block("{", parts, "}")
	case reflect.Func, reflect.Chan:
		if v.IsNil() {
			return v.Type().String() + "(nil)"
		}

		return v.Type().String()
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return v.Type().String() + "(nil)"
		}
		if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 && utf8.Valid(v.Bytes()) {
			return v.Type().String() + "(" + strconv.Quote(string(v.Bytes())) + ")"
		}
		parts := make([]string, v.Len())
		for i := range parts {
			parts[i] = formatValue(v.Index(i), depth+1)
		}

		return v.Type().String() + block("{", parts, "}")
	case reflect.Map:
		if v.IsNil() {
			return v.Type().String() + "(nil)"
		}
		parts := make([]string, 0, v.Len())
		for it := v.MapRange(); it.Next(); {
			parts = append(parts, formatValue(it.Key(), depth+1)+": "+formatValue(it.Value(), depth+1))
		}
		slices.Sort(parts)

		return v.Type().String() + block("{", parts, "}")
	default:
		return fmt.Sprint(v)
	}
}

func block(open string, parts []string, end string) string {
	line := strings.Join(parts, ", ")
	if len(line) <= 60 && !strings.Contains(line, "\n") {
		return open + line + end
	}

	return open + "\n  " + strings.ReplaceAll(strings.Join(parts, ",\n"), "\n", "\n  ") + ",\n" + end
}

// diff shows how got differs from want, line by line.
func diff(want, got string) string {
	a, b := strings.Split(want, "\n"), strings.Split(got, "\n")
	var out strings.Builder
	line := func(mark, text string) { out.WriteString(mark + " " + text + "\n") }
	if len(a)*len(b) > maxCells {
		for _, text := range a {
			line("-", text)
		}
		for _, text := range b {
			line("+", text)
		}

		return strings.TrimSuffix(out.String(), "\n")
	}
	// common[i][j] is the number of lines that a[i:] and b[j:] share.
	common := make([][]int, len(a)+1)
	for i := range common {
		common[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				common[i][j] = common[i+1][j+1] + 1
			} else {
				common[i][j] = max(common[i+1][j], common[i][j+1])
			}
		}
	}
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			line(" ", a[i])
			i, j = i+1, j+1
		case j == len(b) || i < len(a) && common[i+1][j] >= common[i][j+1]:
			line("-", a[i])
			i++
		default:
			line("+", b[j])
			j++
		}
	}

	return strings.TrimSuffix(out.String(), "\n")
}
