// Package cart is a small example to show how earwig is used.
package cart

import "errors"

// ErrQuantity is returned for a quantity below one.
var ErrQuantity = errors.New("quantity must be positive")

// Cart holds the items someone wants to buy.
type Cart struct {
	items map[string]int
	total int
}

// New returns an empty cart.
func New() *Cart { return &Cart{items: map[string]int{}} }

// Add puts quantity pieces of an item in the cart.
func (c *Cart) Add(name string, price, quantity int) error {
	if quantity <= 0 {
		return ErrQuantity
	}
	c.items[name] += quantity
	c.total += price * quantity

	return nil
}

// Items returns the quantity of each item.
func (c *Cart) Items() map[string]int { return c.items }

// Total returns the price of everything in the cart.
func (c *Cart) Total() int { return c.total }

// Shipping returns the shipping fee. Orders from 5,000 ship for free.
func Shipping(total int) int {
	if total >= 5000 {
		return 0
	}

	return 500
}
