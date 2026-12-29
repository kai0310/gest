package command

import (
	"flag"
	"io"
	"testing"

	// Not a dot import: this package has a Test of its own.
	g "github.com/kai0310/gest"
)

func TestFlags(t *testing.T) {
	defer g.Suite(t)()

	parse := func(args ...string) (*Test, *flag.FlagSet, error) {
		c := &Test{}
		flags := flag.NewFlagSet("test", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		c.Flags(flags)

		return c, flags, flags.Parse(args)
	}

	g.It("passes the flags on the way the gest command reads them", func() {
		c, flags, err := parse("-p", "--filter", "books a flight", "--min=80", "--bail", "./tests/feature")

		g.Expect(err).ToBeNil()
		g.Expect(c.args()).ToEqual([]string{"--filter=books a flight", "-p", "--bail", "--min=80"})
		g.Expect(flags.Args()).ToEqual([]string{"./tests/feature"})
	})

	g.It("passes nothing on when no flag is given", func() {
		c, _, err := parse()

		g.Expect(err).ToBeNil()
		g.Expect(c.args()).ToBeEmpty()
	})

	g.It("leaves the names Laravel Go keeps for itself alone", func(name string) {
		_, flags, _ := parse()

		g.Expect(flags.Lookup(name)).ToBeNil()
	}).With("q", "v", "n", "h", "help", "version")
}
