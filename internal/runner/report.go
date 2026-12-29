package runner

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// event is one line of go test -json.
type event struct {
	Action      string
	Package     string
	ImportPath  string
	Test        string
	Output      string
	Elapsed     float64
	FailedBuild string
}

type test struct {
	name     string
	label    string
	parent   *test
	children int
	// failedChild says that a subtest failed, which fails the parent too.
	failedChild bool
	// result is pass, fail or skip, or unfinished for a test that was still
	// running when its package ended.
	result  string
	elapsed float64
	output  []string
	// paused is set while a parallel test waits to go on. Such a test cannot
	// start subtests.
	paused bool
	// failed is the place of the test among those that reported a failure.
	failed int
}

type pkg struct {
	name    string
	result  string
	elapsed float64
	tests   []*test
	byName  map[string]*test
	output  []string
	build   string
	fails   int
}

type report struct {
	packages []*pkg
	byName   map[string]*pkg
	builds   map[string][]string
	done     func(*pkg)
}

func newReport(done func(*pkg)) *report {
	return &report{byName: map[string]*pkg{}, builds: map[string][]string{}, done: done}
}

// add reads a line. It returns false when it is not a line of go test -json.
func (r *report) add(line []byte) bool {
	var e event
	if json.Unmarshal(line, &e) != nil || e.Action == "" {
		return false
	}
	if e.Action == "build-output" {
		r.builds[e.ImportPath] = append(r.builds[e.ImportPath], e.Output)

		return true
	}
	if e.Package == "" {
		return true
	}
	p := r.byName[e.Package]
	if p == nil {
		p = &pkg{name: e.Package, byName: map[string]*test{}}
		r.byName[e.Package], r.packages = p, append(r.packages, p)
	}
	if e.Test == "" {
		switch e.Action {
		case "output":
			p.output = append(p.output, e.Output)
		case "pass", "fail", "skip":
			p.result, p.elapsed, p.build = e.Action, e.Elapsed, e.FailedBuild
			p.close()
			r.done(p)
		}

		return true
	}

	if e.Action == "run" {
		// With -count, a name that already has a result runs again.
		if old := p.byName[e.Test]; old != nil && old.result != "" {
			delete(p.byName, e.Test)
		}
	}
	t := p.test(e.Test)
	switch e.Action {
	case "output":
		if !boilerplate.MatchString(e.Output) {
			t.output = append(t.output, e.Output)
		}
	case "pause":
		t.paused = true
	case "cont":
		t.paused = false
	case "pass", "fail", "skip":
		t.result, t.elapsed = e.Action, e.Elapsed
		if e.Action == "fail" {
			p.fails++
			t.failed = p.fails
		}
	}

	return true
}

// finish closes the packages that never ended as failed.
func (r *report) finish() {
	for _, p := range r.packages {
		if p.result == "" {
			p.result = "fail"
			p.close()
			r.done(p)
		}
	}
}

var boilerplate = regexp.MustCompile(`^(=== (RUN|PAUSE|CONT|NAME)\s|\s*--- (PASS|FAIL|SKIP|BENCH): )`)

// test finds or adds a test. A name may hold a slash of its own, so the
// parent is the longest name among the tests that are running: a test that
// has ended or is paused cannot start a subtest.
func (p *pkg) test(name string) *test {
	if t := p.byName[name]; t != nil {
		return t
	}
	t := &test{name: name, label: name}
	for i := len(name) - 1; i > 0; i-- {
		if name[i] != '/' {
			continue
		}
		if parent := p.byName[name[:i]]; parent != nil && parent.result == "" && !parent.paused {
			t.parent, t.label = parent, name[i+1:]
			parent.children++

			break
		}
	}
	p.byName[name], p.tests = t, append(p.tests, t)

	return t
}

// notSelected is what a test function of the library reports when --filter,
// --group or --todos leaves it no tests. It is not worth a line.
const notSelected = "gest: no test here matches the selection"

func (p *pkg) close() {
	p.tests = slices.DeleteFunc(p.tests, func(t *test) bool {
		return t.children == 0 && t.result == "skip" && t.reason() == notSelected
	})
	for _, t := range p.tests {
		if t.result == "" {
			// A panic or a timeout ended the package while the test ran.
			t.result = "unfinished"
			if p.result == "pass" {
				t.result = "pass"
			}
		}
		if t.result == "fail" && t.parent != nil {
			t.parent.failedChild = true
		}
	}
	for _, t := range p.tests {
		t.givePanic(p)
	}
}

// givePanic moves a panic, which go test prints as output of an enclosing
// test, to the test that panicked: the last one below it to report a failure.
func (t *test) givePanic(p *pkg) {
	at := slices.IndexFunc(t.output, func(line string) bool { return strings.HasPrefix(line, "panic: ") })
	if at < 0 || t.children == 0 {
		return
	}
	var culprit *test
	for _, c := range p.tests {
		if c.children == 0 && c.failed > 0 && c.below(t) && (culprit == nil || c.failed > culprit.failed) {
			culprit = c
		}
	}
	if culprit != nil {
		culprit.output, t.output = append(culprit.output, t.output[at:]...), t.output[:at]
	}
}

func (t *test) below(ancestor *test) bool {
	for at := t.parent; at != nil; at = at.parent {
		if at == ancestor {
			return true
		}
	}

	return false
}

// path returns the names from the outermost test in. go test turns spaces
// into underscores, so subtests get their spaces back.
func (t *test) path() []string {
	if t.parent == nil {
		return []string{t.label}
	}

	return append(t.parent.path(), strings.ReplaceAll(t.label, "_", " "))
}

// leaf reports whether the test counts as one. A test with subtests counts
// only when it failed by itself.
func (t *test) leaf() bool {
	return t.children == 0 || t.result == "fail" && !t.failedChild
}

func (p *pkg) leaves() []*test {
	var leaves []*test
	for _, t := range p.tests {
		if t.leaf() {
			leaves = append(leaves, t)
		}
	}

	return leaves
}

type failure struct {
	title  []string
	output string
	// note marks the output of a parent whose subtests failed. It may hold a
	// failure of its own or only logs, so it is shown but not counted.
	note bool
}

func (p *pkg) failures() []failure {
	if p.result != "fail" {
		return nil
	}
	var found []failure
	for _, t := range p.leaves() {
		output := strings.Join(t.output, "")
		if t.result == "fail" || t.result == "unfinished" && strings.TrimSpace(output) != "" {
			found = append(found, failure{title: t.path(), output: output})
		}
	}
	for _, t := range p.tests {
		if output := strings.Join(t.output, ""); t.result == "fail" && !t.leaf() && strings.TrimSpace(output) != "" {
			found = append(found, failure{title: t.path(), output: output, note: true})
		}
	}
	// A failure of no test, such as a build error or an exit in TestMain.
	if len(found) == 0 {
		found = append(found, failure{output: strings.Join(p.output, "")})
	}

	return found
}

var location = regexp.MustCompile(`(?m)^\s*(\S+\.go):(\d+): ?`)

// failedAt returns the file and line to show for a failure: the first line
// that reads as a failed expectation, or else the last line of output, since
// logs usually come before the failure.
func failedAt(output string) (file string, line int, ok bool) {
	all := location.FindAllStringSubmatchIndex(output, -1)
	if len(all) == 0 {
		return "", 0, false
	}
	at := all[len(all)-1]
	for _, m := range all {
		if strings.HasPrefix(output[m[1]:], "expected ") {
			at = m

			break
		}
	}
	line, _ = strconv.Atoi(output[at[4]:at[5]])

	return output[at[2]:at[3]], line, true
}

func (t *test) reason() string {
	text := strings.Join(t.output, "")
	if at := location.FindStringIndex(text); at != nil {
		text = text[at[1]:]
	}

	return strings.TrimSpace(text)
}
