// Names that hold a slash, which go test also uses between a test and its
// subtests.
package names

import (
	"testing"

	. "github.com/kai0310/earwig"
)

func TestNames(t *testing.T) {
	defer Suite(t)()

	It("routes", func(path string) {
		Expect(path).ToStartWith("/")
	}).With(Dataset{
		"api":    {"/api"},
		"api/v1": {"/api/v1"},
		"api/v2": {"api/v2"},
	})

	It("parses a", func() {})
	It("parses a/b", func() {})
}
