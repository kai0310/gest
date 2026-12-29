package cart_test

import (
	"testing"

	. "github.com/kai0310/earwig"
	"github.com/kai0310/earwig/examples/cart"
)

func TestCart(t *testing.T) {
	defer Suite(t)()

	var c *cart.Cart

	BeforeEach(func() {
		c = cart.New()
	})

	It("starts empty", func() {
		Expect(c.Items()).ToBeEmpty()
		Expect(c.Total()).ToBe(0)
	})

	Describe("with two apples", func() {
		BeforeEach(func() {
			Expect(c.Add("apple", 150, 2)).ToBeNil()
		})

		It("adds up the total", func() {
			Expect(c.Total()).ToBe(300).
				And(c.Items()).ToHaveKey("apple").Not.ToHaveKey("orange")
		})
	})

	It("rejects a quantity below one", func(quantity int) {
		Expect(c.Add("apple", 150, quantity)).ToMatchError(cart.ErrQuantity)
	}).With(0, -1)

	Test("shipping is free from 5,000", func(total, fee int) {
		Expect(cart.Shipping(total)).ToBe(fee)
	}).With(Dataset{
		"just below": {4999, 500},
		"exactly":    {5000, 0},
	})

	Todo("applies a coupon")
}
