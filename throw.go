package earwig

import (
	"errors"
	"fmt"
	"strings"
)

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
