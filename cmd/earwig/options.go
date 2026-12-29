package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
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
