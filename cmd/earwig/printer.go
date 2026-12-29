package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	bold     = "1"
	dim      = "2"
	red      = "31"
	green    = "32"
	yellow   = "33"
	cyan     = "36"
	onRed    = "1;97;41"
	onGreen  = "1;30;42"
	onYellow = "1;30;43"
)

// slow is the number of seconds from which the time of a test is shown.
const slow = 0.01

type printer struct {
	w              io.Writer
	color, compact bool
}

func (p printer) paint(style, text string) string {
	if !p.color || text == "" {
		return text
	}

	return "\x1b[" + style + "m" + text + "\x1b[0m"
}

func (p printer) line(parts ...string) {
	fmt.Fprintln(p.w, strings.TrimRight("  "+strings.Join(parts, " "), " "))
}

func (p printer) pkg(pkg *pkg) {
	leaves := pkg.leaves()
	if len(leaves) == 0 && pkg.result != "fail" {
		return
	}
	badge := p.paint(onGreen, " PASS ")
	if pkg.result == "fail" {
		badge = p.paint(onRed, " FAIL ")
	}
	p.line(badge, pkg.name)
	if p.compact {
		return
	}
	for _, t := range leaves {
		path := strings.Join(t.path(), p.paint(dim, " › "))
		switch t.result {
		case "pass":
			elapsed := ""
			if t.elapsed >= slow {
				elapsed = p.paint(dim, fmt.Sprintf("%.2fs", t.elapsed))
			}
			p.line(p.paint(green, "✓"), path, elapsed)
		case "skip":
			mark, reason := p.paint(yellow, "-"), t.reason()
			if reason == "TODO" {
				mark = p.paint(cyan, "…")
			}
			if reason != "" {
				reason = p.paint(dim, "→ "+strings.ReplaceAll(reason, "\n", " "))
			}
			p.line(mark, path, reason)
		case "unfinished":
			p.line(p.paint(red, "?"), path, p.paint(dim, "→ did not finish"))
		default:
			p.line(p.paint(red, "⨯"), path)
		}
	}
	fmt.Fprintln(p.w)
}

func (p printer) failures(r *report, dirs map[string]string) {
	for _, pkg := range r.packages {
		for _, f := range pkg.failures() {
			output, badge := f.output, p.paint(onRed, " FAILED ")
			if f.note {
				badge = p.paint(onYellow, " OUTPUT ")
			}
			if pkg.build != "" {
				output = strings.Join(r.builds[pkg.build], "") + output
			}
			fmt.Fprintln(p.w, "  "+p.paint(dim, strings.Repeat("─", 60)))
			p.line(badge, p.paint(bold, pkg.name), strings.Join(f.title, p.paint(dim, " › ")))
			for line := range strings.Lines(strings.Trim(output, "\n")) {
				line = strings.TrimRight(line, "\n")
				switch text := strings.TrimLeft(line, " "); {
				case strings.HasPrefix(text, "- "):
					line = p.paint(green, line)
				case strings.HasPrefix(text, "+ "):
					line = p.paint(red, line)
				}
				p.line(line)
			}
			if !f.note {
				p.source(dirs[pkg.name], f.output)
			}
			fmt.Fprintln(p.w)
		}
	}
}

// source prints the lines around the place where the test failed.
func (p printer) source(dir, output string) {
	file, number, ok := failedAt(output)
	if !ok {
		return
	}
	// go test gives a path from the package for tests, and from the working
	// directory for build errors.
	var lines []string
	for _, path := range []string{filepath.Join(dir, file), file} {
		if content, err := os.ReadFile(path); err == nil {
			lines = strings.Split(string(content), "\n")

			break
		}
	}
	if number < 1 || number > len(lines) {
		return
	}
	fmt.Fprintln(p.w)
	for n := max(1, number-2); n <= min(len(lines), number+2); n++ {
		text := strings.ReplaceAll(lines[n-1], "\t", "    ")
		if n == number {
			p.line(p.paint(red, "➜"), fmt.Sprintf("%4d │ %s", n, text))
		} else {
			p.line(" ", p.paint(dim, fmt.Sprintf("%4d │ %s", n, text)))
		}
	}
}

func (p printer) summary(r *report, took time.Duration, failed bool) {
	count := map[string]int{}
	broken := 0
	for _, pkg := range r.packages {
		failedTests := 0
		for _, t := range pkg.leaves() {
			result := t.result
			if result == "skip" && t.reason() == "TODO" {
				result = "todo"
			}
			if result == "fail" || result == "unfinished" {
				failedTests++
			}
			count[result]++
		}
		if pkg.result == "fail" && failedTests == 0 {
			broken++
		}
	}
	var parts []string
	for _, k := range []struct{ key, word, style string }{{"fail", "failed", red}, {"unfinished", "did not finish", red}, {"todo", "todo", cyan}, {"skip", "skipped", yellow}, {"pass", "passed", green}} {
		if count[k.key] > 0 {
			parts = append(parts, p.paint(k.style, fmt.Sprintf("%d %s", count[k.key], k.word)))
		}
	}
	if len(parts) == 0 {
		parts = []string{"none"}
	}
	if p.compact {
		fmt.Fprintln(p.w)
	}
	p.line(p.paint(dim, "Tests:   "), strings.Join(parts, ", "))
	if broken > 0 {
		p.line(p.paint(dim, "Packages:"), p.paint(red, fmt.Sprintf("%d could not be tested", broken)))
	}
	p.line(p.paint(dim, "Duration:"), fmt.Sprintf("%.2fs", took.Seconds()))
	if failed {
		p.line(p.paint(dim, "Result:  "), p.paint(onRed, " FAIL "))
	}
}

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
	defer f.Close()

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

func (p printer) coverage(packages map[string]covered, least float64) bool {
	var total covered
	fmt.Fprintln(p.w)
	for _, name := range slices.Sorted(maps.Keys(packages)) {
		c := packages[name]
		total.hit, total.all = total.hit+c.hit, total.all+c.all
		p.line(fmt.Sprintf("%5.1f%%", c.percent()), p.paint(dim, name))
	}
	// Compared as shown, so that 66.7% is not below a minimum of 66.7.
	ok := math.Round(total.percent()*10)/10 >= least
	style := green
	if !ok {
		style = red
	}
	text := p.paint(style, fmt.Sprintf("%5.1f%%", total.percent())) + " total"
	if !ok {
		text += p.paint(red, fmt.Sprintf(" (below the minimum of %.1f%%)", least))
	}
	p.line(text)

	return ok
}
