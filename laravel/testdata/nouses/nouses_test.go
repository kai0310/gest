// A test package that forgot to call Uses.
package nouses

import (
	"testing"

	. "github.com/kai0310/earwig"
	. "github.com/kai0310/earwig/laravel"
)

func TestWithoutUses(t *testing.T) {
	defer Suite(t)()

	AfterEach(func() { TravelBack() })

	It("says what to do", func() {
		Get("/")
	})

	It("says it again", func() {
		Get("/")
	})
}
