// Command earwig runs go test and prints the results the way Pest does.
//
//	earwig [--compact] [--coverage] [--min=80] [--no-color] [packages and go test flags]
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const usage = `earwig runs "go test" and prints the results in a readable way.

Usage: earwig [flags] [packages and go test flags]

  --compact     print only packages, failures and the summary
  --coverage    print the coverage of each package
  --min=N       fail when the total coverage is below N percent (implies --coverage)
  --no-color    print without colors (NO_COLOR also works)
  --version     print the version
  --help        print this help

Everything else is passed to go test. Without packages, earwig tests ./...

  earwig ./cart -run TestCart -race

To keep the coverage profile, pass -coverprofile=FILE.
`

type options struct {
	compact, coverage, noColor, help, version bool
	min                                       float64
	// profile is where the coverage profile is kept, when the user asks for it.
	profile string
	args    []string
}

func parse(args []string) (options, error) {
	var o options
	for i, arg := range args {
		if arg == "-args" || arg == "--args" {
			// What follows is for the test binary.
			o.args = append(o.args, args[i:]...)

			break
		}
		switch name, value, _ := strings.Cut(arg, "="); name {
		case "--compact":
			o.compact = true
		case "--coverage":
			o.coverage = true
		case "--no-color":
			o.noColor = true
		case "--help", "-h":
			o.help = true
		case "--version":
			o.version = true
		case "--min":
			n, err := strconv.ParseFloat(value, 64)
			if err != nil || !(n >= 0 && n <= 100) {
				return o, fmt.Errorf("--min needs a number from 0 to 100, such as --min=80")
			}
			o.min, o.coverage = n, true
		case "-json", "--json":
			// Always passed, so not passed twice.
		case "-coverprofile", "--coverprofile":
			if value == "" {
				return o, errors.New("write the coverage profile as -coverprofile=FILE")
			}
			o.profile, o.coverage = value, true
		default:
			o.args = append(o.args, arg)
		}
	}
	if at, found := packages(o.args); !found {
		o.args = slices.Insert(o.args, at, "./...")
	}

	return o, nil
}

// flags lists the flags of go test that take no value. The value of any other
// flag may be the next argument.
var flags = []string{
	"a", "asan", "benchmem", "c", "cover", "failfast", "fullpath", "json", "linkshared", "modcacherw", "msan",
	"n", "race", "short", "trimpath", "v", "work", "x",
}

// packages reports whether the arguments name a package, and where one would
// go: before the arguments of the test binary.
func packages(args []string) (at int, found bool) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch name := strings.TrimLeft(arg, "-"); {
		case arg == "-args" || arg == "--args":
			return i, false
		case !strings.HasPrefix(arg, "-"):
			return i, true
		case !strings.Contains(arg, "=") && !slices.Contains(flags, name):
			i++
		}
	}

	return len(args), false
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	o, err := parse(args)
	if err != nil {
		fmt.Fprintln(stderr, "earwig:", err)

		return 2
	}
	if o.help {
		fmt.Fprint(stdout, usage)

		return 0
	}
	if o.version {
		fmt.Fprintln(stdout, "earwig", version())

		return 0
	}

	goArgs := []string{"test", "-json"}
	profile := o.profile
	if o.coverage && profile == "" {
		dir, err := os.MkdirTemp("", "earwig-")
		if err != nil {
			fmt.Fprintln(stderr, "earwig:", err)

			return 2
		}
		defer os.RemoveAll(dir)
		profile = filepath.Join(dir, "cover.out")
	}
	if o.coverage {
		goArgs = append(goArgs, "-coverprofile="+profile)
	}

	// When stopped, earwig stops go test and still prints what ran so far.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	started := time.Now()
	cmd := exec.Command("go", append(goArgs, o.args...)...)
	cmd.Stderr = stderr
	isolate(cmd)
	pipe, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		fmt.Fprintln(stderr, "earwig:", err)

		return 2
	}

	// exited guards the process: once it has been waited for, its id may
	// belong to another process.
	var mu sync.Mutex
	exited := false
	done := make(chan struct{})
	defer close(done)
	go func() {
		for asked := 1; ; asked++ {
			select {
			case <-signals:
				mu.Lock()
				switch {
				case exited:
				case asked == 1:
					interrupt(cmd)
				default:
					// Tests that ignore the interrupt are killed on the second ask.
					kill(cmd)
				}
				mu.Unlock()
			case <-done:
				return
			}
		}
	}()

	p := printer{w: stdout, color: !o.noColor && useColor(stdout), compact: o.compact}
	r := newReport(p.pkg)
	reader := bufio.NewReader(pipe)
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 && !r.add(line) {
			stderr.Write(line)
		}
		if err != nil {
			break
		}
	}
	waitErr := cmd.Wait()
	mu.Lock()
	exited = true
	mu.Unlock()
	r.finish()

	code := 0
	if waitErr != nil {
		code = 1
		var exit *exec.ExitError
		if errors.As(waitErr, &exit) && exit.ExitCode() > 0 {
			code = exit.ExitCode()
		}
	}
	p.failures(r, sourceDirs(r))
	p.summary(r, time.Since(started), code != 0)
	if o.coverage {
		cover, err := readCoverage(profile)
		if err != nil {
			fmt.Fprintln(stderr, "earwig: no coverage was written:", err)

			return max(code, 1)
		}
		if !p.coverage(cover, o.min) {
			code = max(code, 1)
		}
	}

	return code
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
