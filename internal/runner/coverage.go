package runner

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type covered struct{ hit, all int }

func (c covered) percent() float64 {
	if c.all == 0 {
		return 100
	}

	return 100 * float64(c.hit) / float64(c.all)
}

// readCoverage counts the statements of a coverage profile by package. A
// block that is listed several times counts once.
func readCoverage(path string) (map[string]covered, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	type block struct {
		size int
		hit  bool
	}
	blocks := map[string]block{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 || fields[0] == "mode:" {
			continue
		}
		// Read from the end: the file name may hold spaces.
		at := strings.Join(fields[:len(fields)-2], " ")
		size, err := strconv.Atoi(fields[len(fields)-2])
		if err != nil {
			return nil, err
		}
		blocks[at] = block{size: size, hit: blocks[at].hit || fields[len(fields)-1] != "0"}
	}
	packages := map[string]covered{}
	for at, b := range blocks {
		file := at[:max(0, strings.LastIndex(at, ":"))]
		name := file[:max(0, strings.LastIndex(file, "/"))]
		c := packages[name]
		c.all += b.size
		if b.hit {
			c.hit += b.size
		}
		packages[name] = c
	}

	return packages, scanner.Err()
}

func (p printer) coverage(packages map[string]covered, least, exactly float64) bool {
	var total covered
	fmt.Fprintln(p.w)
	for _, name := range slices.Sorted(maps.Keys(packages)) {
		c := packages[name]
		total.hit, total.all = total.hit+c.hit, total.all+c.all
		p.line(fmt.Sprintf("%5.1f%%", c.percent()), p.paint(dim, name))
	}
	// Compared as shown, so that 66.7% is not below a minimum of 66.7.
	shown := math.Round(total.percent()*10) / 10
	problem := ""
	switch {
	case shown < least:
		problem = fmt.Sprintf(" (below the minimum of %.1f%%)", least)
	case exactly >= 0 && shown != math.Round(exactly*10)/10:
		problem = fmt.Sprintf(" (not exactly %.1f%%)", exactly)
	}
	ok := problem == ""
	style := green
	if !ok {
		style = red
	}
	text := p.paint(style, fmt.Sprintf("%5.1f%%", total.percent())) + " total" + p.paint(red, problem)
	p.line(text)

	return ok
}
