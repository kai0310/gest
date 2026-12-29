// Tests to choose from with GEST_FILTER, GEST_GROUP and the like.
package selection

import (
	"testing"

	. "github.com/kai0310/gest"
)

func TestCart(t *testing.T) {
	defer Suite(t)()

	BeforeAll(func() { This().Log("cart is set up") })

	It("starts empty", func() {})

	Describe("checkout", func() {
		BeforeAll(func() { This().Log("checkout is set up") })

		It("charges the card", func() {}).Group("slow")
		It("sends a receipt", func() {})
	}).Group("payments")

	It("rounds", func(amount int) {}).With(Dataset{"up": {5}, "down": {4}})

	Todo("applies a coupon")
}

func TestUser(t *testing.T) {
	defer Suite(t)()

	It("signs in", func() {})
	It("is charged", func() { Expect(1).ToBe(2) }).Group("payments")
}

func TestPlain(t *testing.T) {}
