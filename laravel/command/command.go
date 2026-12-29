// Package command adds a test command to a Laravel Go application, the
// counterpart of php artisan test:
//
//	laravel test
//	laravel test --parallel --filter "books a flight"
//	laravel test --coverage --min=80
//
// Add it to the commands of the application, in commands/commands.go:
//
//	var All = []laravel.Command{
//		&command.Test{},
//	}
//
// The command runs go test, so it needs the Go command and the source of the
// application. It is meant for development and CI, not for a deployed binary.
package command

import (
	"context"
	"errors"
	"flag"
	"os/exec"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"github.com/kai0310/gest/internal/runner"
)

// Test is the test command. It takes the flags of the gest command and the
// packages to test. Flags of go test go after "--":
//
//	laravel test ./tests/... -- -race -run TestWelcome
type Test struct {
	flags  []runner.Flag
	values []*string
	set    []*bool
}

// Name returns "test".
func (*Test) Name() string { return "test" }

// Description is shown in the list of commands.
func (*Test) Description() string { return "Run the application's tests" }

// Flags declares the flags of the gest command.
func (t *Test) Flags(flags *flag.FlagSet) {
	t.flags = runner.Flags()
	t.values, t.set = make([]*string, len(t.flags)), make([]*bool, len(t.flags))
	for i, f := range t.flags {
		if f.Value {
			t.values[i] = flags.String(f.Name, "", f.Usage)
		} else {
			t.set[i] = flags.Bool(f.Name, false, f.Usage)
		}
	}
}

// Arguments describes what may follow the flags.
func (*Test) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "PACKAGE", Description: "The packages to test, such as ./tests/feature; omit them to test ./...", Many: true},
	}
}

// Run runs the tests and exits with the status of the gest command.
func (t *Test) Run(_ context.Context, c *console.Console) error {
	if _, err := exec.LookPath("go"); err != nil {
		return errors.New("the test command runs go test, and the go command was not found; run it where the application is developed")
	}
	if code := runner.Run(append(t.args(), c.Args...), c.Stdout(), c.Stderr()); code != 0 {
		return console.Exit(code)
	}

	return nil
}

// args writes the flags that were given the way the gest command reads them.
func (t *Test) args() []string {
	var args []string
	for i, f := range t.flags {
		name := "--" + f.Name
		if len(f.Name) == 1 {
			name = "-" + f.Name
		}
		switch {
		case f.Value && *t.values[i] != "":
			args = append(args, name+"="+*t.values[i])
		case !f.Value && *t.set[i]:
			args = append(args, name)
		}
	}

	return args
}
