// Package runner is the gest command: it runs go test and prints the results
// the way Pest does.
package runner

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"
)

// Run runs go test with the arguments of the gest command, prints the results
// and returns the exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	return run(args, stdout, stderr)
}

func run(args []string, stdout, stderr io.Writer) int {
	o, err := parse(args)
	if err != nil {
		fmt.Fprintln(stderr, "gest:", err)

		return 2
	}
	if o.help {
		fmt.Fprint(stdout, usage)

		return 0
	}
	if o.version {
		fmt.Fprintln(stdout, "gest", version())

		return 0
	}

	testArgs, any, err := choose(o)
	if err != nil {
		fmt.Fprintln(stderr, "gest:", err)

		return 2
	}
	if !any {
		fmt.Fprintln(stdout, "\n  No packages to test.")

		return 0
	}

	profile, cleanup, err := coverProfile(o)
	if err != nil {
		fmt.Fprintln(stderr, "gest:", err)

		return 2
	}
	defer cleanup()
	goArgs := []string{"test", "-json"}
	if o.coverage {
		goArgs = append(goArgs, "-coverprofile="+profile)
	}

	signals := forwardSignals()
	defer signals.stop()

	started := time.Now()
	cmd := exec.Command("go", append(goArgs, testArgs...)...)
	cmd.Stderr = stderr
	cmd.Env = append(os.Environ(), o.env...)
	isolate(cmd)
	pipe, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		fmt.Fprintln(stderr, "gest:", err)

		return 2
	}

	signals.to(cmd)

	p := printer{w: stdout, color: o.colors == "always" || o.colors == "auto" && useColor(stdout), compact: o.compact}
	r := newReport(p.pkg)
	read(pipe, r, stderr)
	code := exitCode(cmd.Wait())
	signals.to(nil)
	r.finish()

	p.failures(r, sourceDirs(r))
	p.summary(r, time.Since(started), code != 0)
	if o.slowest {
		p.slowest(r)
	}
	if o.junit != "" {
		if err := writeJUnit(o.junit, r); err != nil {
			fmt.Fprintln(stderr, "gest: the JUnit file was not written:", err)
			code = max(code, 1)
		}
	}
	if o.coverage {
		cover, err := readCoverage(profile)
		if err != nil {
			fmt.Fprintln(stderr, "gest: no coverage was written:", err)

			return max(code, 1)
		}
		if !p.coverage(cover, o.min, o.exactly) {
			code = max(code, 1)
		}
		if o.html != "" {
			if out, err := exec.Command("go", "tool", "cover", "-html="+profile, "-o", o.html).CombinedOutput(); err != nil {
				fmt.Fprintln(stderr, "gest: the coverage page was not written:", strings.TrimSpace(string(out)))
				code = max(code, 1)
			}
		}
	}

	return code
}

// coverProfile returns where go test writes the coverage profile: the file
// the user asked for, or one in a temporary directory that cleanup removes.
func coverProfile(o options) (path string, cleanup func(), err error) {
	if !o.coverage || o.profile != "" {
		return o.profile, func() {}, nil
	}
	dir, err := os.MkdirTemp("", "gest-")
	if err != nil {
		return "", nil, err
	}

	return filepath.Join(dir, "cover.out"), func() { _ = os.RemoveAll(dir) }, nil
}

// read feeds the output of go test to the report. Lines that are not test
// events, such as a message of the go command itself, go to stderr.
func read(output io.Reader, r *report, stderr io.Writer) {
	reader := bufio.NewReader(output)
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 && !r.add(line) {
			_, _ = stderr.Write(line)
		}
		if err != nil {
			return
		}
	}
}

// exitCode turns the result of waiting for go test into an exit code.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		return exit.ExitCode()
	}

	return 1
}

func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}

	return "(devel)"
}

func useColor(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("FORCE_COLOR") != "" {
		return true
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()

	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// sourceDirs finds the directories of the packages that failed. They only
// serve to show the failing lines, so nothing is reported when it fails.
func sourceDirs(r *report) map[string]string {
	dirs := map[string]string{}
	args := []string{"list", "-e", "-f", "{{.ImportPath}}\t{{.Dir}}"}
	for _, pkg := range r.packages {
		if len(pkg.failures()) > 0 {
			args = append(args, pkg.name)
		}
	}
	if len(args) == 4 {
		return dirs
	}
	out, _ := exec.Command("go", args...).Output()
	for line := range strings.Lines(string(out)) {
		if name, dir, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok {
			dirs[name] = dir
		}
	}

	return dirs
}
