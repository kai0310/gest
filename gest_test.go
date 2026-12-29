package gest_test

import (
	"errors"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	. "github.com/kai0310/gest"
)

func TestOrder(t *testing.T) {
	var log []string
	add := func(text string) func() { return func() { log = append(log, text) } }
	// Registered first, so it runs after everything else.
	t.Cleanup(func() {
		want := []string{
			"before all",
			"before", "a", "after 1", "after 2",
			"inner before all", "before", "inner before", "b", "inner after", "after 1", "after 2", "inner after all",
			"after all",
		}
		if !slices.Equal(log, want) {
			t.Errorf("got  %q\nwant %q", log, want)
		}
	})
	defer Suite(t)()

	BeforeAll(add("before all"))
	AfterAll(add("after all"))
	AfterEach(add("after 1"))
	AfterEach(add("after 2"))
	It("a", add("a"))
	Describe("group", func() {
		BeforeAll(add("inner before all"))
		AfterAll(add("inner after all"))
		BeforeEach(add("inner before"))
		AfterEach(add("inner after"))
		It("b", add("b"))
	})
	Describe("skipped group", func() {
		BeforeAll(add("must not run"))
		It("c", add("must not run"))
	}).Skip()
	// A hook registered after the tests applies to them too.
	BeforeEach(add("before"))
}

func TestDatasets(t *testing.T) {
	defer Suite(t)()

	var names []string
	seen := func() { names = append(names, strings.TrimPrefix(This().Name(), t.Name()+"/")) }

	It("adds", func(a, b int, sum float64) {
		seen()
		Expect(float64(a + b)).ToBe(sum)
	}).With(Rows{{1, 2, 3}, {2, 3, 5.0}})

	Test("named", func(s string, err error) {
		seen()
		Expect(err).ToBeNil()
	}).With(Dataset{"two": {"b", nil}, "one": {"a", nil}})

	Test("combined", func(s string, n uint8) { seen() }).With("a", "b").With(1, 2)

	type id string
	Test("converted", func(key id, ratio float64, list []int) {
		Expect(key).ToBe("a").And(ratio).ToBe(2).And(list).ToHaveCount(2)
	}).With(Rows{{"a", 2, []int{1, 2}}})

	AfterAll(func() {
		Expect(names).ToEqual([]string{
			"it_adds_with_(1,_2,_3)", "it_adds_with_(2,_3,_5)",
			"named_with_one", "named_with_two",
			`combined_with_("a")_/_(1)`, `combined_with_("a")_/_(2)`, `combined_with_("b")_/_(1)`, `combined_with_("b")_/_(2)`,
		})
	})
}

func TestLooseNumbers(t *testing.T) {
	defer Suite(t)()

	It("compares numbers of another type by value", func() {
		Expect([]int64{1, 2}).Each(func(n *Expectation[any]) {
			n.ToBeGreaterThan(0).ToBeLessThanOrEqual(2).Not.ToBe(3)
		}).And(uint8(7)).ToBe(7).ToEqual(7).ToBeIn([]any{6, 7})
	})
}

func TestAfterEachRunsBeforeTheCleanups(t *testing.T) {
	defer Suite(t)()

	var dir string
	closed := false
	BeforeEach(func() {
		dir = This().TempDir()
		This().Cleanup(func() { closed = true })
	})
	AfterEach(func() {
		_, err := os.Stat(dir)
		Expect(err).ToBeNil()
		Expect(This().Context().Err()).ToBeNil()
		Expect(closed).ToBeFalse()
	})

	It("still has what the test set up", func() {})
}

func TestLet(t *testing.T) {
	defer Suite(t)()

	built := 0
	value := Let(func() *int { built++; return new(int) })

	It("builds the value once in a test", func() {
		*value()++
		Expect(*value()).ToBe(1).And(built).ToBe(1)
	})

	It("builds another value for the next test", func() {
		Expect(*value()).ToBe(0).And(built).ToBe(2)
	})

	It("is not built when it is not used", func() {
		Expect(built).ToBe(2)
	})
}

func TestModifiers(t *testing.T) {
	defer Suite(t)()

	bad := func() { This().Error("must not run") }
	It("is skipped", bad).Skip("reason")
	It("is skipped on a condition", bad).SkipIf(true, "reason")
	ran := false
	It("runs when the condition is false", func() { ran = true }).SkipIf(false, "reason")
	AfterAll(func() { Expect(ran).ToBeTrue() })
	It("has no body")
	It("has a body that is not finished", bad).Todo()
	Todo("later")

	broken := errors.New("broken")
	It("throws", func() { panic(broken) }).Throws(broken, "bro")
	It("throws for each row", func(s string) { panic(s) }).With("boom").Throws("boom")
}

func TestParallel(t *testing.T) {
	defer Suite(t)()

	value := Let(func() *string { return new(string) })
	var ready sync.WaitGroup
	ready.Add(3)

	Describe("group", func() {
		BeforeEach(func() { *value() = This().Name() })

		It("runs at the same time with its own values", func(int) {
			ready.Done()
			// Unless they run in parallel, this waits for the others forever.
			ready.Wait()
			Expect(*value()).ToBe(This().Name())

			// A goroutine started by the test belongs to the test.
			var got string
			var done sync.WaitGroup
			done.Go(func() { got = *value() })
			done.Wait()
			Expect(got).ToBe(This().Name())
		}).With(1, 2, 3)
	}).Parallel()
}

func TestNestedGoroutines(t *testing.T) {
	defer Suite(t)()

	It("finds the test when it is the only one", func() {
		got := make(chan string)
		go func() { go func() { got <- This().Name() }() }()
		Expect(<-got).ToBe(This().Name())
	})
}

func goTest(t *testing.T, env []string, pkg string) (string, error) {
	t.Helper()
	cmd := exec.Command("go", "test", "-count=1", "-v", pkg)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()

	return string(out), err
}

func TestSelection(t *testing.T) {
	defer Suite(t)()

	It("runs what the environment chooses", func(env string, ran, left []string) {
		out, _ := goTest(This(), []string{env}, "./testdata/selection")
		Expect(out).ToContain(toAny(ran)...).Not.ToContain(toAny(left)...)
	}).With(Dataset{
		"a filter":                   {"GEST_FILTER=receipt", []string{"it_sends_a_receipt", "checkout is set up", "--- SKIP: TestUser"}, []string{"it_starts_empty", "charges"}},
		"a filter on a row":          {"GEST_FILTER=rounds with up", []string{"it_rounds_with_up"}, []string{"it_rounds_with_down", "checkout is set up"}},
		"a filter that ignores case": {"GEST_FILTER=^testcart › IT STARTS", []string{"it_starts_empty"}, []string{"it_rounds"}},
		"an excluded name":           {"GEST_EXCLUDE_FILTER=cart", []string{"--- SKIP: TestCart", "it_signs_in"}, []string{"cart is set up"}},
		"a group":                    {"GEST_GROUP=slow", []string{"it_charges_the_card"}, []string{"it_sends_a_receipt", "it_is_charged"}},
		"a group of a Describe":      {"GEST_GROUP=payments", []string{"it_charges_the_card", "it_sends_a_receipt", "it_is_charged"}, []string{"it_signs_in"}},
		"an excluded group":          {"GEST_EXCLUDE_GROUP=payments", []string{"it_starts_empty", "it_signs_in"}, []string{"checkout", "it_is_charged"}},
		"the todos":                  {"GEST_TODOS=1", []string{"--- SKIP: TestCart/applies_a_coupon"}, []string{"it_starts_empty", "cart is set up"}},
		"text that is not a pattern": {"GEST_FILTER=(", []string{"--- SKIP: TestCart", "--- SKIP: TestUser"}, []string{"it_"}},
	}).Parallel()
}

func toAny(texts []string) []any {
	out := make([]any, len(texts))
	for i, text := range texts {
		out[i] = text
	}

	return out
}

func TestOnly(t *testing.T) {
	defer Suite(t)()

	It("runs the marked tests", func() {
		out, err := goTest(This(), []string{"CI="}, "./testdata/only")
		Expect(err).ToBeNil()
		Expect(out).ToContain("--- PASS: TestOnly/group/it_runs", "--- SKIP: TestOnly/it_is_left_out")
	}).Parallel()

	It("fails on CI", func() {
		out, err := goTest(This(), []string{"CI=true"}, "./testdata/only")
		Expect(err).Not.ToBeNil()
		Expect(out).ToContain("Only() must not be left")
	}).Parallel()
}

// A mistake is reported with the line to fix.
func TestMistakes(t *testing.T) {
	defer Suite(t)()

	source, err := os.ReadFile("testdata/mistakes/mistakes_test.go")
	if err != nil {
		t.Fatal(err)
	}
	output := sync.OnceValue(func() string {
		out, _ := goTest(This(), nil, "./testdata/mistakes")

		return out
	})
	rows := Rows{}
	for i, line := range strings.Split(string(source), "\n") {
		if _, message, ok := strings.Cut(line, "// WANT "); ok {
			rows = append(rows, []any{i + 1, message})
		}
	}
	It("are shown with the line", func(line int, message string) {
		Expect(output()).ToContain("mistakes_test.go:" + strconv.Itoa(line) + ": " + message)
	}).With(rows)

	It("in the data are shown", func() {
		Expect(output()).ToContain(
			"the test takes arguments (1); give them with With",
			"the test takes 1 arguments, but With gives 2",
			`argument 1 of the test is int, but With gives "a" (string)`,
			"argument 1 of the test is uint8, but With gives 300 (int)",
			"argument 1 of the test is uint8, but With gives -1 (int)",
			"no tests are defined",
			"expected the test to throw",
			"no tests ran; write defer Suite(t)()",
			"a value from Let could not be built earlier in this test",
			"--- PASS: TestOnlyOnASkippedTest/it_still_runs",
			"mistakes_test.go:91: expected 1",
			"the after hook of the outer scope ran",
			"mistakes_test.go:65: setup failed",
			"mistakes_test.go:76: expected 1",
			"--- PASS: TestAfterAllThatFails/it_passes",
		)
		Expect(output()).Not.ToContain("panic:", "must not run", "nil pointer")
	})
}

// A failure points at the line of the test, not at this package.
func TestFailures(t *testing.T) {
	defer Suite(t)()

	It("point at the caller", func() {
		source, err := os.ReadFile("testdata/failing/failing_test.go")
		Expect(err).ToBeNil()
		out, err := goTest(This(), nil, "./testdata/failing")
		Expect(err).Not.ToBeNil()

		marks := 0
		for i, line := range strings.Split(string(source), "\n") {
			if strings.Contains(line, "// LINE") {
				marks++
				Expect(out).ToContain("failing_test.go:" + strconv.Itoa(i+1) + ": expected")
			}
		}
		Expect(marks).ToBe(4)
		Expect(out).Not.ToContain("must not be reached", "gest.go:")
		Expect(strings.Count(out, "after hook ran")).ToBe(5)
	})
}
