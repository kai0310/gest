// Tests that fail on purpose. The tests of the package run them and check
// what is printed.
package failing

import (
	"testing"

	. "github.com/kai0310/earwig"
)

type user struct {
	Name, Email string
	Tags        []string
}

func TestFailing(t *testing.T) {
	defer Suite(t)()

	AfterEach(func() { This().Log("after hook ran") })

	It("reports the line of the caller", func() {
		Expect(1 + 1).ToBe(3) // LINE
		This().Log("must not be reached")
	})

	It("shows a diff", func() {
		got := user{Name: "Hanako Yamada", Email: "hanako@example.com", Tags: []string{"admin", "night shift"}}
		want := user{Name: "Hanako Yamada", Email: "taro@example.com", Tags: []string{"admin", "night shift"}}
		Expect(got).ToEqual(want) // LINE
	})

	It("reports each element", func() {
		Expect([]int{1, 0}).Each(func(n *Expectation[any]) {
			n.ToBeGreaterThan(0) // LINE
		})
	})

	It("reports a row", func(n int) {
		Expect(n).ToBe(1) // LINE
	}).With(2)

	It("passes and/or has a slash", func() {})
	It("is skipped", func() {}).Skip("not ready")
	Todo("is written later")
}
