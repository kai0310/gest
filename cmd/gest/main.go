// Command gest runs go test and prints the results the way Pest does.
package main

import (
	"os"

	"github.com/kai0310/gest/internal/runner"
)

func main() {
	os.Exit(runner.Run(os.Args[1:], os.Stdout, os.Stderr))
}
