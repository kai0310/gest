package runner

import (
	"encoding/xml"
	"fmt"
	"os"
	"strings"
)

type junitSuites struct {
	XMLName xml.Name     `xml:"testsuites"`
	Suites  []junitSuite `xml:"testsuite"`
}

type junitSuite struct {
	Name     string      `xml:"name,attr"`
	Tests    int         `xml:"tests,attr"`
	Failures int         `xml:"failures,attr"`
	Skipped  int         `xml:"skipped,attr"`
	Time     string      `xml:"time,attr"`
	Cases    []junitCase `xml:"testcase"`
}

type junitCase struct {
	Name      string        `xml:"name,attr"`
	Classname string        `xml:"classname,attr"`
	Time      string        `xml:"time,attr"`
	Failure   *junitMessage `xml:"failure,omitempty"`
	Skipped   *junitMessage `xml:"skipped,omitempty"`
}

type junitMessage struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

// writeJUnit writes the results as JUnit XML, which CI services read.
func writeJUnit(path string, r *report) error {
	var doc junitSuites
	for _, pkg := range r.packages {
		suite := junitSuite{Name: pkg.name, Time: fmt.Sprintf("%.3f", pkg.elapsed)}
		for _, t := range pkg.leaves() {
			c := junitCase{Name: strings.Join(t.path(), " › "), Classname: pkg.name, Time: fmt.Sprintf("%.3f", t.elapsed)}
			output := strings.Join(t.output, "")
			switch t.result {
			case "fail", "unfinished":
				suite.Failures++
				c.Failure = &junitMessage{Message: firstLine(output), Text: output}
			case "skip":
				suite.Skipped++
				c.Skipped = &junitMessage{Message: t.reason()}
			}
			suite.Tests++
			suite.Cases = append(suite.Cases, c)
		}
		if pkg.result == "fail" && suite.Failures == 0 {
			// The package did not build, or failed outside of a test.
			suite.Tests, suite.Failures = suite.Tests+1, 1
			output := strings.Join(pkg.output, "")
			suite.Cases = append(suite.Cases, junitCase{Name: pkg.name, Classname: pkg.name, Failure: &junitMessage{Message: firstLine(output), Text: output}})
		}
		doc.Suites = append(doc.Suites, suite)
	}
	data, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, append([]byte(xml.Header), append(data, '\n')...), 0o644)
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")

	return strings.TrimSpace(line)
}
