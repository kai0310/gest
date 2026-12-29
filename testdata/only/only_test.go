package only

import (
	"testing"

	. "github.com/kai0310/gest"
)

func TestOnly(t *testing.T) {
	defer Suite(t)()

	It("is left out", func() { This().Error("must not run") })
	Describe("group", func() {
		It("runs", func() {})
	}).Only()
}
