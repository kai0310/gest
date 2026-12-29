package laravel_test

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	. "github.com/kai0310/earwig"
)

func goTest(pkg string) string {
	out, _ := exec.Command("go", "test", "-count=1", "-v", pkg).CombinedOutput()

	return string(out)
}

func TestFailures(t *testing.T) {
	defer Suite(t)()

	It("point at the line of the test", func() {
		source, err := os.ReadFile("testdata/failing/failing_test.go")
		Expect(err).ToBeNil()
		out := goTest("./testdata/failing")

		marks := 0
		for i, line := range strings.Split(string(source), "\n") {
			if strings.Contains(line, "// LINE") {
				marks++
				Expect(out).ToContain("failing_test.go:" + strconv.Itoa(i+1) + ": ")
			}
		}
		Expect(marks).ToBe(3)
		Expect(out).Not.ToContain("laravel.go:", "panic:")
	}).Parallel()

	It("say that Uses is missing, in every test", func() {
		out := goTest("./testdata/nouses")

		Expect(strings.Count(out, "laravel: call Uses in an init function of the test package")).ToBe(2)
		Expect(out).Not.ToContain("panic:", "nil pointer")
	}).Parallel()
}
