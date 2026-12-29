// Tests with mistakes in them. The tests of the package run them and check
// what is reported.
package mistakes

import (
	"testing"

	. "github.com/kai0310/earwig"
)

func TestNotAFunc(t *testing.T) {
	defer Suite(t)()
	It("x", 1) // WANT It needs a func without results, not int
}

func TestNoRows(t *testing.T) {
	defer Suite(t)()
	It("x", func(int) {}).With(Rows{}) // WANT With needs at least one row
}

func TestDescribeWith(t *testing.T) {
	defer Suite(t)()
	Describe("x", func() {}).With(1) // WANT With cannot be used on Describe
}

func TestExpectOutside(t *testing.T) {
	defer Suite(t)()
	Expect(1).ToBe(1) // WANT Expect is only available inside It
}

func TestInside(t *testing.T) {
	defer Suite(t)()
	It("x", func() {
		It("y", func() {}) // WANT It cannot be used while a test is running
	})
}

func TestEmpty(t *testing.T) { defer Suite(t)() }

func TestRows(t *testing.T) {
	defer Suite(t)()
	It("has no data", func(int) {})
	It("has too much data", func(int) {}).With(Rows{{1, 2}})
	It("has another type", func(int) {}).With("a")
	It("has a large number", func(uint8) {}).With(300)
	It("has a negative number", func(uint8) {}).With(-1)
	It("does not throw", func() {}).Throws("x")
}

func TestTwice(t *testing.T) {
	defer Suite(t)()
	defer Suite(t)() // WANT Suite is already open in this test function
}

func TestNoDefer(t *testing.T) {
	Suite(t)
	It("never runs", func() { This().Error("must not run") })
}

// Line numbers below are checked by the tests of the package.

func TestLetThatFails(t *testing.T) {
	defer Suite(t)()
	value := Let(func() int {
		This().Fatal("setup failed")

		return 1
	})
	AfterEach(func() { value() })
	It("stops", func() { value() })
	It("still runs", func() {})
}

func TestAfterAllThatFails(t *testing.T) {
	defer Suite(t)()
	AfterAll(func() { Expect(1).ToBe(2) })
	It("passes", func() {})
}

func TestOnlyOnASkippedTest(t *testing.T) {
	defer Suite(t)()
	It("still runs", func() {})
	It("is skipped", func() {}).Only().Skip("not ready")
}

func TestBeforeEachThatFails(t *testing.T) {
	defer Suite(t)()
	AfterEach(func() { This().Log("the after hook of the outer scope ran") })
	Describe("inner", func() {
		var opened *int
		BeforeEach(func() { Expect(1).ToBe(2) })
		BeforeEach(func() { opened = new(int) })
		AfterEach(func() { *opened = 0 })
		It("does not run", func() { This().Error("must not run") })
	})
}
