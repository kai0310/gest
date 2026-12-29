package runner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// choose replaces the packages among the arguments of go test for --dirty and
// --shard. It reports false when no package is left to test.
func choose(o options) (args []string, any bool, err error) {
	first, end := split(o.args)
	pkgs := o.args[first:end]
	if o.dirty {
		if pkgs, err = dirty(); err != nil {
			return nil, false, err
		}
	}
	if o.shards > 0 && len(pkgs) > 0 {
		if pkgs, err = shard(pkgs, o.shard, o.shards); err != nil {
			return nil, false, err
		}
	}

	return slices.Concat(o.args[:first], pkgs, o.args[end:]), len(pkgs) > 0, nil
}

// dirty lists the directories with Go files that git sees as changed, staged
// or new.
func dirty() ([]string, error) {
	var files []string
	for _, args := range [][]string{
		{"ls-files", "--modified", "--others", "--exclude-standard"},
		{"diff", "--name-only", "--cached", "--relative"},
	} {
		out, err := exec.Command("git", args...).Output()
		if err != nil {
			return nil, errors.New("--dirty needs a git repository")
		}
		files = append(files, strings.Fields(string(out))...)
	}
	var dirs []string
	for _, file := range files {
		dir := "./" + filepath.ToSlash(filepath.Dir(file))
		if _, err := os.Stat(file); err != nil || !strings.HasSuffix(file, ".go") || slices.Contains(dirs, dir) {
			continue
		}
		if !slices.Contains(strings.Split(dir, "/"), "testdata") {
			dirs = append(dirs, dir)
		}
	}
	slices.Sort(dirs)

	return own(dirs), nil
}

// own leaves out the directories that belong to another module, such as a
// module nested in this one: go test cannot test them from here.
func own(dirs []string) []string {
	if len(dirs) == 0 {
		return nil
	}
	const format = "{{if .Module}}{{if .Module.Main}}{{.ImportPath}}{{end}}{{end}}"
	out, err := exec.Command("go", append([]string{"list", "-e", "-f", format}, dirs...)...).Output()
	if err != nil {
		// Let go test report what is wrong with them.
		return dirs
	}

	return strings.Fields(string(out))
}

// shard returns one part of the packages the patterns name. The packages are
// dealt out in the order of their names, so every shard of one total sees
// the same split.
func shard(patterns []string, index, total int) ([]string, error) {
	out, err := exec.Command("go", append([]string{"list"}, patterns...)...).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("go list: %s", strings.TrimSpace(string(exit.Stderr)))
		}

		return nil, err
	}
	all := strings.Fields(string(out))
	slices.Sort(all)
	var part []string
	for i, pkg := range all {
		if i%total == index-1 {
			part = append(part, pkg)
		}
	}

	return part, nil
}
