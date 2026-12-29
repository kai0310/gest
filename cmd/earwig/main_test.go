package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	. "github.com/kai0310/earwig"
)

type result struct {
	code        int
	out, errors string
}

func earwigRun(args ...string) result {
	var out, errs bytes.Buffer
	code := run(args, &out, &errs)

	return result{code, out.String(), errs.String()}
}

func TestCommand(t *testing.T) {
	t.Setenv("FORCE_COLOR", "")
	t.Setenv("CI", "")
	defer Suite(t)()

	It("shows failures with the source", func() {
		r := earwigRun("../../testdata/failing", "-count=1")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain(
			" FAIL  github.com/kai0310/earwig/testdata/failing",
			"⨯ TestFailing › it reports the line of the caller",
			"✓ TestFailing › it passes and/or has a slash",
			"- TestFailing › it is skipped → not ready",
			"… TestFailing › is written later → TODO",
			"expected 2",
			"4 failed, 1 todo, 1 skipped, 1 passed",
		)
		Expect(r.out).Not.ToContain("=== RUN", "--- FAIL", "\x1b[")
		Expect(r.out).ToMatch(`➜ +\d+ │ +Expect\(1 \+ 1\)\.ToBe\(3\)`)
	})
	It("points at the failure, not at a log before it", func() {
		r := earwigRun("../../testdata/logs", "-count=1")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain(
			"➜   18 │         Expect(1).ToBe(2)",
			" OUTPUT  github.com/kai0310/earwig/testdata/logs TestLogs",
			"logs_test.go:14: a log of the parent",
			"1 failed",
		).Not.ToContain("2 failed", "⨯ TestLogs\n")
	})

	It("keeps names with a slash apart", func() {
		r := earwigRun("../../testdata/names", "-count=1")
		Expect(r.out).ToContain(
			"✓ TestNames › it routes with api\n",
			"✓ TestNames › it routes with api/v1\n",
			"⨯ TestNames › it routes with api/v2\n",
			"✓ TestNames › it parses a\n",
			"✓ TestNames › it parses a/b\n",
			"1 failed, 4 passed",
		).Not.ToContain("⨯ TestNames\n")
	})

	It("shows every run of a test that runs twice", func() {
		r := earwigRun("../../testdata/flaky", "-count=2")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain(
			"⨯ TestFlaky › it fails on the first run only",
			"✓ TestFlaky › it fails on the first run only",
			"expected 1\n",
			"1 failed, 1 passed",
		).Not.ToContain("could not be tested")
	})

	It("gives a panic to the parallel test that panicked", func() {
		r := earwigRun("../../testdata/crash", "-count=1", "-run", "TestParallelCrash")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain(
			"⨯ TestParallelCrash › it panics\n",
			"? TestParallelCrash › it sleeps → did not finish",
			"1 failed, 1 did not finish",
		)
		Expect(r.out).ToMatch(`FAILED .* TestParallelCrash › it panics\n +panic: boom`)
	})

	It("shows a timeout with the test that did not finish", func() {
		r := earwigRun("../../testdata/slow", "-count=1", "-timeout", "1s")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain("? TestSlow → did not finish", "1 did not finish")
		Expect(r.out).ToMatch(`FAILED .* TestSlow\n +panic: test timed out after 1s`)
	})

	It("hides passing tests when compact", func() {
		r := earwigRun("--compact", "../../testdata/only")
		Expect(r.code).ToBe(0)
		Expect(r.out).ToContain(" PASS ", "1 skipped, 1 passed").Not.ToContain("✓")
	})
	It("shows build errors", func() {
		r := earwigRun("../../testdata/broken")
		Expect(r.code).ToBe(1)
		Expect(r.out + r.errors).ToContain("undefined: undefined")
		Expect(r.out).ToContain("1 could not be tested")
	})
	It("shows panics", func() {
		r := earwigRun("../../testdata/crash", "-run", "TestCrash")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain("⨯ TestCrash › panics", "panic: boom", "1 failed")
		Expect(r.out).ToMatch(`FAILED .* TestCrash › panics\n +panic: boom`)
	})
	It("fails for a package that does not exist", func() {
		r := earwigRun("./missing")
		Expect(r.code).Not.ToBe(0)
		Expect(r.out + r.errors).ToContain("missing")
	})
	Describe("coverage", func() {
		It("passes at the minimum", func() {
			r := earwigRun("--min=100", "../../examples/cart")
			Expect(r.out).ToContain("100.0% total")
			Expect(r.code).ToBe(0)
		})
		It("fails below the minimum", func() {
			r := earwigRun("--min=100", "../../examples/cart", "-run", "TestNothing")
			Expect(r.out).ToContain("below the minimum of 100.0%")
			Expect(r.code).ToBe(1)
		})
		It("keeps the profile when asked", func() {
			path := filepath.Join(This().TempDir(), "cover.out")
			r := earwigRun("-coverprofile="+path, "../../examples/cart")
			Expect(r.out).ToContain("100.0% total")
			content, err := os.ReadFile(path)
			Expect(err).ToBeNil()
			Expect(string(content)).ToStartWith("mode: ")
		})

		It("counts a block once", func() {
			path := filepath.Join(This().TempDir(), "cover.out")
			if err := os.WriteFile(path, []byte("mode: set\na/b/x.go:1.1,2.2 3 0\na/b/x.go:1.1,2.2 3 1\na/b/x.go:3.1,4.2 1 0\n"), 0o600); err != nil {
				This().Fatal(err)
			}
			got, err := readCoverage(path)
			Expect(err).ToBeNil()
			Expect(got).ToEqual(map[string]covered{"a/b": {hit: 3, all: 4}})
		})
	})
}

// Stopping earwig alone, as kill does, leaves no test running.
func TestTermination(t *testing.T) {
	defer Suite(t)()

	It("stops the running tests", func() {
		t := This()
		dir := t.TempDir()
		bin, started := filepath.Join(dir, "earwig"), filepath.Join(dir, "started")
		if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		var out bytes.Buffer
		cmd := exec.Command(bin, "-count=1", "../../testdata/slow")
		cmd.Env = append(os.Environ(), "EARWIG_STARTED="+started)
		cmd.Stdout = &out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		var pid int
		for deadline := time.Now().Add(20 * time.Second); pid == 0; time.Sleep(20 * time.Millisecond) {
			if text, err := os.ReadFile(started); err == nil {
				pid, _ = strconv.Atoi(string(text))
			}
			if time.Now().After(deadline) {
				_ = cmd.Process.Kill()
				t.Fatal("the test did not start")
			}
		}
		at := time.Now()
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		err := cmd.Wait()
		Expect(time.Since(at)).ToBeLessThan(5 * time.Second)
		Expect(err).Not.ToBeNil()
		Expect(out.String()).ToContain("? TestSlow → did not finish", "1 did not finish")

		process, err := os.FindProcess(pid)
		Expect(err).ToBeNil()
		Expect(process.Signal(syscall.Signal(0))).Not.ToBeNil()
	}).SkipIf(runtime.GOOS == "windows", "windows has no SIGTERM")
}

func TestParse(t *testing.T) {
	for _, c := range []struct{ in, want []string }{
		{nil, []string{"./..."}},
		{[]string{"-count=1", "-race"}, []string{"-count=1", "-race", "./..."}},
		{[]string{"-run", "X"}, []string{"-run", "X", "./..."}},
		{[]string{"-run", "X", "./a"}, []string{"-run", "X", "./a"}},
		{[]string{"-v", "-args", "-x"}, []string{"-v", "./...", "-args", "-x"}},
		{[]string{"--compact", "./a", "-run", "X", "-json"}, []string{"./a", "-run", "X"}},
		{[]string{"./a", "-args", "--compact"}, []string{"./a", "-args", "--compact"}},
	} {
		o, err := parse(c.in)
		if err != nil || !slices.Equal(o.args, c.want) {
			t.Errorf("%q: %q %v", c.in, o.args, err)
		}
	}
	for _, bad := range []string{"--min", "--min=x", "--min=NaN", "--min=101", "-coverprofile"} {
		if _, err := parse([]string{bad}); err == nil {
			t.Errorf("%s must be refused", bad)
		}
	}
}

func TestUnfinishedPackagesFail(t *testing.T) {
	r := newReport(func(*pkg) {})
	for line := range strings.Lines(`{"Action":"run","Package":"p","Test":"TestA"}` + "\n") {
		r.add([]byte(line))
	}
	r.finish()
	if n := len(r.packages[0].failures()); n != 1 {
		t.Errorf("%d failures", n)
	}
	if r.add([]byte("not json")) {
		t.Error("text must not be read as an event")
	}
}

func TestFailedAt(t *testing.T) {
	defer Suite(t)()

	It("finds the line of the failure", func(output, file string, line int) {
		gotFile, gotLine, ok := failedAt(output)
		Expect(ok).ToBeTrue()
		Expect(gotFile).ToBe(file).And(gotLine).ToBe(line)
	}).With(Dataset{
		"after a log":                         {"    a_test.go:3: log\n    a_test.go:9: expected 1\n        to be 2\n", "a_test.go", 9},
		"after a log, without an expectation": {"    a_test.go:3: starting\n    a_test.go:9: total is 2\n", "a_test.go", 9},
		"a build error":                       {"dir/a_test.go:5:33: undefined: x\n", "dir/a_test.go", 5},
	})

	It("finds nothing in a panic", func() {
		_, _, ok := failedAt("panic: boom\n\t/src/a_test.go:6 +0x2c\n")
		Expect(ok).ToBeFalse()
	})
}

func TestMinimumIsComparedAsShown(t *testing.T) {
	var out bytes.Buffer
	p := printer{w: &out}
	if !p.coverage(map[string]covered{"a": {hit: 2, all: 3}}, 66.7) {
		t.Errorf("66.7%% must not be below 66.7:\n%s", out.String())
	}
	if p.coverage(map[string]covered{"a": {hit: 2, all: 3}}, 66.8) {
		t.Error("66.7% must be below 66.8")
	}
}

func TestVersion(t *testing.T) {
	r := earwigRun("--version")
	if r.code != 0 || !strings.HasPrefix(r.out, "earwig ") {
		t.Errorf("%d %q", r.code, r.out)
	}
}
