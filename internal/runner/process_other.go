//go:build !unix

package runner

import "os/exec"

func isolate(*exec.Cmd) {}

// interrupt does nothing: on Windows, Ctrl+C reaches go test and the tests
// as well.
func interrupt(*exec.Cmd) {}

func kill(cmd *exec.Cmd) { _ = cmd.Process.Kill() }
