// A test that fails the first time it runs, for go test -count=2.
package flaky

import (
	"testing"

	. "github.com/kai0310/earwig"
)

var runs int

func TestFlaky(t *testing.T) {
	defer Suite(t)()

	It("fails on the first run only", func() {
		runs++
		Expect(runs).Not.ToBe(1)
	})
}
