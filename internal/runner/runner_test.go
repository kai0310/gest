package runner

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

	. "github.com/kai0310/gest"
)

type result struct {
	code        int
	out, errors string
}

func gestRun(args ...string) result {
	var out, errs bytes.Buffer
	code := run(args, &out, &errs)

	return result{code, out.String(), errs.String()}
}

func TestCommand(t *testing.T) {
	t.Setenv("FORCE_COLOR", "")
	t.Setenv("CI", "")
	defer Suite(t)()

	It("shows failures with the source", func() {
		r := gestRun("../../testdata/failing", "-count=1")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain(
			" FAIL  github.com/kai0310/gest/testdata/failing",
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
		r := gestRun("../../testdata/logs", "-count=1")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain(
			"➜   18 │         Expect(1).ToBe(2)",
			" OUTPUT  github.com/kai0310/gest/testdata/logs TestLogs",
			"logs_test.go:14: a log of the parent",
			"1 failed",
		).Not.ToContain("2 failed", "⨯ TestLogs\n")
	})

	It("keeps names with a slash apart", func() {
		r := gestRun("../../testdata/names", "-count=1")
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
		r := gestRun("../../testdata/flaky", "-count=2")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain(
			"⨯ TestFlaky › it fails on the first run only",
			"✓ TestFlaky › it fails on the first run only",
			"expected 1\n",
			"1 failed, 1 passed",
		).Not.ToContain("could not be tested")
	})

	It("gives a panic to the parallel test that panicked", func() {
		r := gestRun("../../testdata/crash", "-count=1", "-run", "TestParallelCrash")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain(
			"⨯ TestParallelCrash › it panics\n",
			"? TestParallelCrash › it sleeps → did not finish",
			"1 failed, 1 did not finish",
		)
		Expect(r.out).ToMatch(`FAILED .* TestParallelCrash › it panics\n +panic: boom`)
	})

	It("shows a timeout with the test that did not finish", func() {
		r := gestRun("../../testdata/slow", "-count=1", "-timeout", "1s")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain("? TestSlow → did not finish", "1 did not finish")
		Expect(r.out).ToMatch(`FAILED .* TestSlow\n +panic: test timed out after 1s`)
	})

	It("runs the tests a filter names, and hides the functions it empties", func() {
		r := gestRun("../../testdata/selection", "--filter", "receipt", "-count=1")
		Expect(r.code).ToBe(0)
		Expect(r.out).ToContain("✓ TestCart › checkout › it sends a receipt").
			Not.ToContain("TestUser", "starts empty", "skipped")
	})

	It("runs a group without another", func() {
		r := gestRun("../../testdata/selection", "--group=payments", "--exclude-group", "slow", "-count=1")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain("it sends a receipt", "⨯ TestUser › it is charged").
			Not.ToContain("charges the card", "TestUser › it signs in")
	})

	It("lists the todos without running the rest", func() {
		r := gestRun("../../testdata/selection", "--todos", "-count=1")
		Expect(r.code).ToBe(0)
		Expect(r.out).ToContain("… TestCart › applies a coupon → TODO", "1 todo").Not.ToContain("TestUser")
	})

	It("stops at the first failure with --bail", func() {
		r := gestRun("../../testdata/selection", "--bail", "--exclude-filter=TestCart", "-count=1")
		Expect(r.out).ToContain("⨯ TestUser › it is charged").Not.ToContain("TestPlain")
	})

	It("lists the slowest tests", func() {
		r := gestRun("../../testdata/slow", "--profile", "-count=1", "-timeout", "1s")
		Expect(r.out).ToContain("Top 10 slowest tests:")
	})

	It("writes JUnit XML", func() {
		file := filepath.Join(This().TempDir(), "junit.xml")
		gestRun("../../testdata/selection", "--log-junit", file, "-count=1")
		data, err := os.ReadFile(file)
		Expect(err).ToBeNil()
		Expect(string(data)).ToContain(
			`<testsuite name="github.com/kai0310/gest/testdata/selection" tests="9" failures="1" skipped="1"`,
			`<testcase name="TestUser › it is charged"`,
			`<failure message="selection_test.go:33: expected 1">`,
			`<skipped message="TODO">`,
		)
	})

	It("tests one shard of the packages", func() {
		one := gestRun("../../testdata/selection", "../../examples/cart", "--shard=1/2", "-count=1")
		two := gestRun("../../testdata/selection", "../../examples/cart", "--shard=2/2", "-count=1")
		Expect(one.out).ToContain("examples/cart").Not.ToContain("testdata/selection")
		Expect(two.out).ToContain("testdata/selection").Not.ToContain("examples/cart")
		Expect(gestRun("../../examples/cart", "--shard=2/2").out).ToContain("No packages to test.")
	})

	It("fails when the coverage is not exactly what is asked", func() {
		Expect(gestRun("../../examples/cart", "--exactly=100", "-count=1").code).ToBe(0)
		r := gestRun("../../examples/cart", "--exactly=50", "-count=1")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain("not exactly 50.0%")
	})

	It("writes the coverage as a page", func() {
		file := filepath.Join(This().TempDir(), "cover.html")
		r := gestRun("../../examples/cart", "--coverage-html", file, "-count=1")
		Expect(r.code).ToBe(0)
		data, err := os.ReadFile(file)
		Expect(err).ToBeNil()
		Expect(string(data)).ToContain("<html", "cart.go")
	})

	It("tests the packages with uncommitted changes", func() {
		dir := This().TempDir()
		write := func(name, text string) {
			Expect(os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)).ToBeNil()
			Expect(os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644)).ToBeNil()
		}
		git := func(args ...string) {
			cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			Expect(err).ToBeNil()
			_ = out
		}
		write("go.mod", "module dirty\n\ngo 1.25\n")
		write("clean/clean_test.go", "package clean\n\nimport \"testing\"\n\nfunc TestClean(t *testing.T) {}\n")
		write("changed/changed_test.go", "package changed\n\nimport \"testing\"\n\nfunc TestChanged(t *testing.T) {}\n")
		git("init", "-q")
		git("add", ".")
		git("commit", "-q", "-m", "first")
		This().Chdir(dir)

		Expect(gestRun("--dirty").out).ToContain("No packages to test.")

		write("changed/changed_test.go", "package changed\n\nimport \"testing\"\n\nfunc TestChangedAgain(t *testing.T) {}\n")
		write("fresh/fresh_test.go", "package fresh\n\nimport \"testing\"\n\nfunc TestFresh(t *testing.T) {}\n")
		// A module of its own inside this one cannot be tested from here.
		write("nested/go.mod", "module nested\n\ngo 1.25\n")
		write("nested/nested_test.go", "package nested\n\nimport \"testing\"\n\nfunc TestNested(t *testing.T) {}\n")
		r := gestRun("--dirty", "-count=1")
		Expect(r.code).ToBe(0)
		Expect(r.out).ToContain("dirty/changed", "dirty/fresh", "TestChangedAgain").Not.ToContain("dirty/clean", "nested")
	})

	It("hides passing tests when compact", func() {
		r := gestRun("--compact", "../../testdata/only")
		Expect(r.code).ToBe(0)
		Expect(r.out).ToContain(" PASS ", "1 skipped, 1 passed").Not.ToContain("✓")
	})
	It("shows build errors", func() {
		r := gestRun("../../testdata/broken")
		Expect(r.code).ToBe(1)
		Expect(r.out + r.errors).ToContain("undefined: undefined")
		Expect(r.out).ToContain("1 could not be tested")
	})
	It("shows panics", func() {
		r := gestRun("../../testdata/crash", "-run", "TestCrash")
		Expect(r.code).ToBe(1)
		Expect(r.out).ToContain("⨯ TestCrash › panics", "panic: boom", "1 failed")
		Expect(r.out).ToMatch(`FAILED .* TestCrash › panics\n +panic: boom`)
	})
	It("fails for a package that does not exist", func() {
		r := gestRun("./missing")
		Expect(r.code).Not.ToBe(0)
		Expect(r.out + r.errors).ToContain("missing")
	})
	Describe("coverage", func() {
		It("passes at the minimum", func() {
			r := gestRun("--min=100", "../../examples/cart")
			Expect(r.out).ToContain("100.0% total")
			Expect(r.code).ToBe(0)
		})
		It("fails below the minimum", func() {
			r := gestRun("--min=100", "../../examples/cart", "-run", "TestNothing")
			Expect(r.out).ToContain("below the minimum of 100.0%")
			Expect(r.code).ToBe(1)
		})
		It("keeps the profile when asked", func() {
			path := filepath.Join(This().TempDir(), "cover.out")
			r := gestRun("-coverprofile="+path, "../../examples/cart")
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

// Stopping gest alone, as kill does, leaves no test running.
func TestTermination(t *testing.T) {
	defer Suite(t)()

	It("stops the running tests", func() {
		t := This()
		dir := t.TempDir()
		bin, started := filepath.Join(dir, "gest"), filepath.Join(dir, "started")
		if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/gest").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		var out bytes.Buffer
		cmd := exec.Command(bin, "-count=1", "../../testdata/slow")
		cmd.Env = append(os.Environ(), "GEST_STARTED="+started)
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
		// Pest's -p and --parallel take no value; with a number they are the flags of go test.
		{[]string{"-p"}, []string{"./..."}},
		{[]string{"-p", "./a"}, []string{"./a"}},
		{[]string{"--parallel", "--compact"}, []string{"./..."}},
		{[]string{"-p", "4"}, []string{"-p", "4", "./..."}},
		{[]string{"-p=4", "./a"}, []string{"-p=4", "./a"}},
		{[]string{"--parallel=4"}, []string{"--parallel=4", "./..."}},
		{[]string{"-parallel", "4", "./a"}, []string{"-parallel", "4", "./a"}},
		{[]string{"--processes=3", "./a"}, []string{"-p=3", "./a"}},
		{[]string{"--processes", "3"}, []string{"-p=3", "./..."}},
		{[]string{"--bail", "./a"}, []string{"-failfast", "./a"}},
		{[]string{"--stop-on-failure"}, []string{"-failfast", "./..."}},
		{[]string{"--order-by=random"}, []string{"-shuffle=on", "./..."}},
		{[]string{"--random-order-seed", "7"}, []string{"-shuffle=7", "./..."}},
		{[]string{"--filter", "a b", "./a"}, []string{"./a"}},
		{[]string{"--filter=a", "-run", "X"}, []string{"-run", "X", "./..."}},
	} {
		o, err := parse(c.in)
		if err != nil || !slices.Equal(o.args, c.want) {
			t.Errorf("%q: %q %v", c.in, o.args, err)
		}
	}
	o, err := parse([]string{"--filter", "a b", "--exclude-filter=c", "--group=x,y", "--exclude-group", "z", "--todos", "--ci", "--shard=2/3", "--colors=never"})
	want := []string{"GEST_FILTER=a b", "GEST_EXCLUDE_FILTER=c", "GEST_GROUP=x,y", "GEST_EXCLUDE_GROUP=z", "GEST_TODOS=1", "CI=true"}
	if err != nil || !slices.Equal(o.env, want) || o.shard != 2 || o.shards != 3 || o.colors != "never" {
		t.Errorf("%+v %v", o, err)
	}
	for _, bad := range []string{
		"--min", "--min=x", "--min=NaN", "--min=101", "-coverprofile", "--exactly=x", "--filter", "--processes=0",
		"--order-by=size", "--random-order-seed=x", "--shard=3/2", "--shard=0/2", "--shard=x", "--colors=blue",
	} {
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
	if !p.coverage(map[string]covered{"a": {hit: 2, all: 3}}, 66.7, -1) {
		t.Errorf("66.7%% must not be below 66.7:\n%s", out.String())
	}
	if p.coverage(map[string]covered{"a": {hit: 2, all: 3}}, 66.8, -1) {
		t.Error("66.7% must be below 66.8")
	}
}

func TestVersion(t *testing.T) {
	r := gestRun("--version")
	if r.code != 0 || !strings.HasPrefix(r.out, "gest ") {
		t.Errorf("%d %q", r.code, r.out)
	}
}
