// A failure that comes after logs. The tests of the command run it and check
// which line is shown. Line numbers matter.
package logs

import (
	"testing"

	. "github.com/kai0310/earwig"
)

func TestLogs(t *testing.T) {
	defer Suite(t)()

	BeforeAll(func() { This().Log("a log of the parent") })
	BeforeEach(func() { This().Log("a log of the hook") })

	It("fails after a log", func() {
		Expect(1).ToBe(2)
	})
}
