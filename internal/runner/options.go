package runner

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const usage = `gest runs "go test" and prints the results in a readable way.

Usage: gest [flags] [packages and go test flags]

Choosing tests
  --filter=PATTERN          run the tests whose name matches
  --exclude-filter=PATTERN  leave out the tests whose name matches
  --group=NAME              run the tests of a group; several with commas
  --exclude-group=NAME      leave out the tests of a group
  --todos                   list the tests that are still to be written
  --dirty                   test the packages with uncommitted changes
  --shard=INDEX/TOTAL       test one part of the packages, such as --shard=1/4
  --ci                      fail when a test is marked with Only()

Running
  --parallel, -p            test packages in parallel; go test already does
  --processes=N             test N packages at a time
  --bail                    stop at the first failure (--stop-on-failure)
  --order-by=random         run the tests in random order
  --random-order-seed=N     run them in the random order of seed N

Reporting
  --compact                 print only packages, failures and the summary
  --profile                 list the ten slowest tests
  --colors=WHEN             never, always or auto (--no-color, NO_COLOR)
  --log-junit=FILE          write the results as JUnit XML

Coverage
  --coverage                print the coverage of each package
  --min=N                   fail when the total coverage is below N percent
  --exactly=N               fail when the total coverage is not N percent
  --coverage-html=FILE      write the coverage as an HTML page

  --version                 print the version
  --help                    print this help

A value can follow its flag after "=" or as the next argument. Everything else
is passed to go test. Without packages, gest tests ./...

  gest ./cart -run TestCart -race

To keep the coverage profile, pass -coverprofile=FILE.
`

type options struct {
	compact, coverage, help, version bool
	// colors is never, always or auto.
	colors string
	// min is the least coverage to accept. exactly is the only one, or
	// negative when any will do.
	min, exactly float64
	// profile is where the coverage profile is kept, when the user asks for it.
	profile string
	// html and junit are files to write, or empty.
	html, junit string
	// slowest asks for the list of the slowest tests.
	slowest bool
	dirty   bool
	// shard and shards choose one part of the packages; shards is 0 for all.
	shard, shards int
	// env is added to the environment of go test.
	env []string
	// args are the packages and the flags of go test.
	args []string
}

// valued lists the flags of gest that take a value.
var valued = []string{
	"--filter", "--exclude-filter", "--group", "--exclude-group", "--shard", "--processes", "--order-by",
	"--random-order-seed", "--colors", "--log-junit", "--min", "--exactly", "--coverage-html",
}

func parse(args []string) (options, error) {
	o := options{colors: "auto", exactly: -1}
	var goFlags []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-args" || arg == "--args" {
			// What follows is for the test binary.
			o.args = append(o.args, args[i:]...)

			break
		}
		name, value, hasValue := strings.Cut(arg, "=")
		if slices.Contains(valued, name) && !hasValue {
			if i+1 == len(args) {
				return o, fmt.Errorf("%s needs a value, such as %s=…", name, name)
			}
			i++
			value = args[i]
		}
		switch name {
		case "--compact":
			o.compact = true
		case "--coverage":
			o.coverage = true
		case "--no-color":
			o.colors = "never"
		case "--help", "-h":
			o.help = true
		case "--version":
			o.version = true
		case "--profile":
			o.slowest = true
		case "--dirty":
			o.dirty = true
		case "--todos":
			o.env = append(o.env, "GEST_TODOS=1")
		case "--ci":
			o.env = append(o.env, "CI=true")
		case "--bail", "--stop-on-failure", "--stop-on-defect":
			goFlags = append(goFlags, "-failfast")
		case "--filter":
			o.env = append(o.env, "GEST_FILTER="+value)
		case "--exclude-filter":
			o.env = append(o.env, "GEST_EXCLUDE_FILTER="+value)
		case "--group":
			o.env = append(o.env, "GEST_GROUP="+value)
		case "--exclude-group":
			o.env = append(o.env, "GEST_EXCLUDE_GROUP="+value)
		case "--colors":
			if !slices.Contains([]string{"never", "always", "auto"}, value) {
				return o, errors.New("--colors is never, always or auto")
			}
			o.colors = value
		case "--log-junit":
			o.junit = value
		case "--coverage-html":
			o.html, o.coverage = value, true
		case "--min", "--exactly":
			n, err := strconv.ParseFloat(value, 64)
			if err != nil || !(n >= 0 && n <= 100) {
				return o, fmt.Errorf("%s needs a number from 0 to 100, such as %s=80", name, name)
			}
			if o.coverage = true; name == "--min" {
				o.min = n
			} else {
				o.exactly = n
			}
		case "--processes":
			if n, err := strconv.Atoi(value); err != nil || n < 1 {
				return o, errors.New("--processes needs a number from 1, such as --processes=4")
			}
			goFlags = append(goFlags, "-p="+value)
		case "--order-by":
			switch value {
			case "random":
				goFlags = append(goFlags, "-shuffle=on")
			case "default":
			default:
				return o, errors.New("--order-by is random or default; go test has no other order")
			}
		case "--random-order-seed":
			if _, err := strconv.ParseInt(value, 10, 64); err != nil {
				return o, errors.New("--random-order-seed needs a number")
			}
			goFlags = append(goFlags, "-shuffle="+value)
		case "--shard":
			index, total, _ := strings.Cut(value, "/")
			o.shard, _ = strconv.Atoi(index)
			o.shards, _ = strconv.Atoi(total)
			if o.shard < 1 || o.shard > o.shards {
				return o, errors.New("write the shard as --shard=INDEX/TOTAL, such as --shard=1/4")
			}
		case "-p", "--parallel", "-parallel":
			// Pest's flag takes no value. With a number it is the flag of
			// go test: -p for packages, -parallel for tests within one.
			if hasValue || i+1 < len(args) && isNumber(args[i+1]) {
				o.args = append(o.args, arg)
			}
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
	o.args = append(goFlags, o.args...)
	if at, found := packages(o.args); !found {
		o.args = slices.Insert(o.args, at, "./...")
	}

	return o, nil
}

func isNumber(s string) bool {
	_, err := strconv.Atoi(s)

	return err == nil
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
	first, end := split(args)

	return end, first < end
}

// split finds the packages among the arguments: they are args[first:end].
// Flags come before them, and the arguments of the test binary after.
func split(args []string) (first, end int) {
	first = -1
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch name := strings.TrimLeft(arg, "-"); {
		case arg == "-args" || arg == "--args":
			if first < 0 {
				first = i
			}

			return first, i
		case !strings.HasPrefix(arg, "-"):
			if first < 0 {
				first = i
			}
		case first >= 0:
			// go test reads a flag after the packages as a flag still.
			return first, i
		case !strings.Contains(arg, "=") && !slices.Contains(flags, name):
			i++
		}
	}
	if first < 0 {
		first = len(args)
	}

	return first, len(args)
}

// Flag describes a flag of the gest command, for a program that passes its
// own flags on to Run.
type Flag struct {
	// Name is the flag without its dashes.
	Name string
	// Value says that the flag takes a value.
	Value bool
	Usage string
}

// Flags lists the flags of the gest command that choose, run and report
// tests. It leaves out --help and --version.
func Flags() []Flag {
	return []Flag{
		{"filter", true, "Run the tests whose name matches `PATTERN`"},
		{"exclude-filter", true, "Leave out the tests whose name matches `PATTERN`"},
		{"group", true, "Run the tests of the group `NAME`; several with commas"},
		{"exclude-group", true, "Leave out the tests of the group `NAME`"},
		{"todos", false, "List the tests that are still to be written"},
		{"dirty", false, "Test the packages with uncommitted changes"},
		{"shard", true, "Test one part of the packages, as `INDEX/TOTAL`"},
		{"ci", false, "Fail when a test is marked with Only()"},
		{"parallel", false, "Test packages in parallel; go test already does"},
		{"p", false, "Short for --parallel"},
		{"processes", true, "Test `N` packages at a time"},
		{"bail", false, "Stop at the first failure"},
		{"stop-on-failure", false, "Stop at the first failure"},
		{"order-by", true, "Run the tests in this `ORDER`: random or default"},
		{"random-order-seed", true, "Run the tests in the random order of seed `N`"},
		{"compact", false, "Print only packages, failures and the summary"},
		{"profile", false, "List the ten slowest tests"},
		{"colors", true, "`WHEN` to use colors: never, always or auto"},
		{"log-junit", true, "Write the results as JUnit XML to `FILE`"},
		{"coverage", false, "Print the coverage of each package"},
		{"min", true, "Fail when the total coverage is below `N` percent"},
		{"exactly", true, "Fail when the total coverage is not `N` percent"},
		{"coverage-html", true, "Write the coverage as an HTML page to `FILE`"},
	}
}
